// Package chatbotutils provides a simple stateless chatbot.
//
// See chatbotutils.spec.md for the specification.
package chatbotutils

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotutilsoptions"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

const (
	// WebhookPath is the path of the webhook processing a message.
	WebhookPath = "/api/v1/webhook/process_message"

	// MetricsPath is the path of the metrics endpoint.
	MetricsPath = "/metrics"

	// maxMessageBytes is the maximum size of a message received by the webhook.
	maxMessageBytes = 1 << 20 // 1 MiB

	// shutdownTimeout is the time running requests get to finish on shutdown.
	shutdownTimeout = 5 * time.Second
)

type chatbot struct {
	port     int
	metrics  bool
	handlers []chatbotinterfaces.MessageHandler

	registry        *prometheus.Registry
	requestsTotal   *prometheus.CounterVec
	requestDuration prometheus.Summary
}

// NewChatbot creates a new chatbot.
//
// It returns an error if the options are invalid, so an invalid
// configuration fails at startup and not at the first request.
func NewChatbot(options *chatbotutilsoptions.NewChatBotOptions) (chatbotinterfaces.Chatbot, error) {
	err := options.Validate()
	if err != nil {
		return nil, err
	}

	port, err := options.GetPort()
	if err != nil {
		return nil, err
	}

	ret := &chatbot{
		port:     port,
		metrics:  options.Metrics,
		handlers: slices.Clone(options.MessageHandler),
	}

	if ret.metrics {
		ret.initMetrics()
	}

	return ret, nil
}

func (c *chatbot) initMetrics() {
	// A dedicated registry avoids conflicts if multiple chatbots exist in one process.
	c.registry = prometheus.NewRegistry()

	c.requestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "chatbot_requests_total",
			Help: "Total number of requests to the chatbot webhook by HTTP status code.",
		},
		[]string{"status"},
	)

	c.requestDuration = prometheus.NewSummary(prometheus.SummaryOpts{
		Name:       "chatbot_request_duration_seconds",
		Help:       "Duration of requests to the chatbot webhook in seconds.",
		Objectives: map[float64]float64{0.5: 0.05, 0.9: 0.01, 0.99: 0.001},
	})

	c.registry.MustRegister(
		c.requestsTotal,
		c.requestDuration,
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)
}

// Run starts the chatbot and blocks until ctx is cancelled or an error occurs.
// It returns nil if the chatbot was stopped by cancelling ctx.
func (c *chatbot) Run(ctx context.Context) error {
	addr := ":" + strconv.Itoa(c.port)

	logging.LogInfoByCtxf(ctx, "Run chatbot started. Webhook is available at '%s%s'. Metrics enabled: '%v'.", addr, WebhookPath, c.metrics)

	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", addr)
	if err != nil {
		return tracederrors.TracedErrorf("Listen on '%s' failed: %w", addr, err)
	}

	// The requests keep the values (e.g. logging settings) of ctx but are not
	// cancelled immediately. This way the graceful shutdown can finish them.
	requestCtx := context.WithoutCancel(ctx)

	server := &http.Server{
		Handler:           c.newMux(),
		ReadHeaderTimeout: 10 * time.Second,
		BaseContext:       func(net.Listener) context.Context { return requestCtx },
	}

	serveErr := make(chan error, 1)
	go func() {
		serveErr <- server.Serve(listener)
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(requestCtx, shutdownTimeout)
		defer cancel()

		err = server.Shutdown(shutdownCtx)
		if err != nil {
			return tracederrors.TracedErrorf("Shutdown of the chatbot webserver failed: %w", err)
		}
	case err = <-serveErr:
		if !errors.Is(err, http.ErrServerClosed) {
			return tracederrors.TracedErrorf("Chatbot webserver failed: %w", err)
		}
	}

	logging.LogInfoByCtxf(ctx, "Run chatbot finished. Chatbot stopped.")

	return nil
}

func (c *chatbot) newMux() *http.ServeMux {
	ret := http.NewServeMux()
	ret.HandleFunc(WebhookPath, c.handleProcessMessage)

	if c.metrics {
		ret.Handle(MetricsPath, promhttp.HandlerFor(c.registry, promhttp.HandlerOpts{}))
	}

	return ret
}

// processMessage processes a single message. The first matching handler is
// executed. If no handler matches, chatbotinterfaces.ErrNoMatchingHandler is returned.
func (c *chatbot) processMessage(ctx context.Context, message string) (string, error) {
	for _, handler := range c.handlers {
		matches, err := handler.Matches(ctx, message)
		if err != nil {
			return "", tracederrors.TracedErrorf("Matching message handler failed: %w", err)
		}

		if matches {
			return handler.Handle(ctx, message)
		}
	}

	return "", tracederrors.TracedErrorf("%w", chatbotinterfaces.ErrNoMatchingHandler)
}

func (c *chatbot) handleProcessMessage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	start := time.Now()
	status := http.StatusOK

	defer func() {
		c.observeRequest(status, time.Since(start))
	}()

	if r.Method != http.MethodPost {
		status = http.StatusMethodNotAllowed
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "only POST is allowed", status)
		return
	}

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxMessageBytes))
	if err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			status = http.StatusRequestEntityTooLarge
			http.Error(w, "message too large", status)
			return
		}

		status = http.StatusBadRequest
		http.Error(w, "reading message failed", status)
		return
	}

	response, err := c.processMessage(ctx, string(body))
	if err != nil {
		if errors.Is(err, chatbotinterfaces.ErrNoMatchingHandler) {
			status = http.StatusNotFound
			http.Error(w, chatbotinterfaces.ErrNoMatchingHandler.Error(), status)
			return
		}

		status = http.StatusInternalServerError
		logging.LogInfoByCtxf(ctx, "Processing message failed: %v", err)
		http.Error(w, "internal server error", status)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(status)

	_, err = io.WriteString(w, response)
	if err != nil {
		logging.LogInfoByCtxf(ctx, "Writing response failed: %v", err)
	}
}

func (c *chatbot) observeRequest(status int, duration time.Duration) {
	if !c.metrics {
		return
	}

	c.requestsTotal.WithLabelValues(strconv.Itoa(status)).Inc()
	c.requestDuration.Observe(duration.Seconds())
}

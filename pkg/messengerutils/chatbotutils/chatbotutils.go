// Package chatbotutils provides a simple stateless chatbot.
//
// See chatbotutils.spec.md for the specification.
package chatbotutils

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotmessagehandler"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotmessagehandler/chatbotmessagehandleroptions"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotutilsoptions"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

const (
	// WebhookPath is the path of the webhook processing a message.
	WebhookPath = "/api/v1/webhook/process_message"

	// MetricsPath is the path of the metrics endpoint.
	MetricsPath = "/metrics"

	// HealthzPath is the path of the liveness endpoint.
	HealthzPath = "/healthz"

	// ReadyzPath is the path of the readiness endpoint.
	ReadyzPath = "/readyz"

	// DeferredFailedResponse is posted if the final response of a deferred handler failed.
	// The details of the error are only logged.
	DeferredFailedResponse = "Sorry, processing your message failed."

	// maxMessageBytes is the maximum size of a message received by the webhook.
	maxMessageBytes = 1 << 20 // 1 MiB

	// maxLoggedPayloadBytes is the maximum number of payload bytes written to the log.
	// The webhook accepts messages up to 1 MiB which must not end up in a single log line.
	maxLoggedPayloadBytes = 1024

	// shutdownTimeout is the time running requests and running deferred responses get to finish on shutdown.
	shutdownTimeout = 5 * time.Second

	// deferredTimeout is the maximum time the final response of a deferred handler may take.
	deferredTimeout = 5 * time.Minute
)

type chatbot struct {
	port        int
	metrics     bool
	zulipToken  string
	zulipClient *zulipClient // nil if deferred responses are not available.
	handlers    []chatbotinterfaces.MessageHandler

	// backgroundCtx is the context of the deferred responses. It is set by Run.
	backgroundCtx context.Context
	// background tracks the running deferred responses.
	background sync.WaitGroup

	// ready is true while the webserver is serving and not shutting down.
	ready atomic.Bool

	registry        *prometheus.Registry
	requestsTotal   *prometheus.CounterVec
	requestDuration prometheus.Summary
}

// processResult is the result of processing a message.
type processResult struct {
	// Response is the response to send at once.
	Response string

	// Final is only set for deferred responses. It returns the final response.
	Final func(ctx context.Context) (string, error)
}

// NewChatbot creates a new chatbot.
//
// A help handler (responding to "help" and "?") is added in front of the
// configured message handlers. This way it can not be shadowed by another handler.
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

	helpHandler := chatbotmessagehandler.NewHelpHandler(&chatbotmessagehandleroptions.NewHelpHandlerOptions{
		Name:           options.GetName(),
		Description:    options.GetDescription(),
		MessageHandler: options.MessageHandler,
	})

	handlers := []chatbotinterfaces.MessageHandler{helpHandler}
	handlers = append(handlers, options.MessageHandler...)

	ret := &chatbot{
		port:       port,
		metrics:    options.Metrics,
		zulipToken: options.ZulipToken,
		handlers:   handlers,
	}

	if options.IsZulipApiConfigured() {
		zulipUrl, err := options.GetZulipUrl()
		if err != nil {
			return nil, err
		}

		ret.zulipClient = newZulipClient(zulipUrl, strings.TrimSpace(options.ZulipApiKey))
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
//
// The readiness endpoint reports ready as soon as the webserver is serving
// and not ready as soon as the shutdown begins.
func (c *chatbot) Run(ctx context.Context) error {
	addr := ":" + strconv.Itoa(c.port)

	logging.LogInfoByCtxf(
		ctx,
		"Run chatbot started. Webhook is available at '%s%s', health at '%s' and '%s'. Metrics enabled: '%v'. Zulip token check enabled: '%v'. Zulip deferred responses enabled: '%v'.",
		addr, WebhookPath, HealthzPath, ReadyzPath, c.metrics, c.zulipToken != "", c.zulipClient != nil,
	)

	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", addr)
	if err != nil {
		return tracederrors.TracedErrorf("Listen on '%s' failed: %w", addr, err)
	}

	// The requests keep the values (e.g. logging settings) of ctx but are not
	// cancelled immediately. This way the graceful shutdown can finish them.
	requestCtx := context.WithoutCancel(ctx)

	// The deferred responses outlive their request. They are cancelled if they
	// do not finish in time on shutdown.
	backgroundCtx, cancelBackground := context.WithCancel(requestCtx)
	defer cancelBackground()
	c.backgroundCtx = backgroundCtx

	server := &http.Server{
		Handler:           c.newMux(),
		ReadHeaderTimeout: 10 * time.Second,
		BaseContext:       func(net.Listener) context.Context { return requestCtx },
	}

	serveErr := make(chan error, 1)
	go func() {
		serveErr <- server.Serve(listener)
	}()

	c.ready.Store(true)
	defer c.ready.Store(false)

	select {
	case <-ctx.Done():
		// Report not ready first, so traffic can be drained before the shutdown.
		c.ready.Store(false)

		shutdownCtx, cancel := context.WithTimeout(requestCtx, shutdownTimeout)
		defer cancel()

		err = server.Shutdown(shutdownCtx)
		if err != nil {
			return tracederrors.TracedErrorf("Shutdown of the chatbot webserver failed: %w", err)
		}

		// All requests are finished, so no new deferred response can start.
		c.waitForBackground(ctx, cancelBackground)
	case err = <-serveErr:
		if !errors.Is(err, http.ErrServerClosed) {
			return tracederrors.TracedErrorf("Chatbot webserver failed: %w", err)
		}
	}

	logging.LogInfoByCtxf(ctx, "Run chatbot finished. Chatbot stopped.")

	return nil
}

// waitForBackground waits until the running deferred responses are finished.
// After shutdownTimeout they are cancelled.
func (c *chatbot) waitForBackground(ctx context.Context, cancelBackground context.CancelFunc) {
	finished := make(chan struct{})
	go func() {
		c.background.Wait()
		close(finished)
	}()

	select {
	case <-finished:
	case <-time.After(shutdownTimeout):
		logging.LogInfoByCtxf(ctx, "Deferred responses are still running after '%s'. They are cancelled.", shutdownTimeout)
		cancelBackground()
	}
}

func (c *chatbot) newMux() *http.ServeMux {
	ret := http.NewServeMux()
	ret.HandleFunc(WebhookPath, c.handleProcessMessage)

	// GET patterns also match HEAD. All other methods result in 405.
	ret.HandleFunc("GET "+HealthzPath, c.handleHealthz)
	ret.HandleFunc("GET "+ReadyzPath, c.handleReadyz)

	if c.metrics {
		ret.Handle(MetricsPath, promhttp.HandlerFor(c.registry, promhttp.HandlerOpts{}))
	}

	return ret
}

// handleHealthz is the liveness endpoint. It is always ok as long as the webserver answers.
func (c *chatbot) handleHealthz(w http.ResponseWriter, r *http.Request) {
	writePlainText(r.Context(), w, http.StatusOK, "ok")
}

// handleReadyz is the readiness endpoint. It is ok while the chatbot is
// serving and not ready as soon as the shutdown begins.
func (c *chatbot) handleReadyz(w http.ResponseWriter, r *http.Request) {
	if !c.ready.Load() {
		writePlainText(r.Context(), w, http.StatusServiceUnavailable, "not ready")
		return
	}

	writePlainText(r.Context(), w, http.StatusOK, "ok")
}

func writePlainText(ctx context.Context, w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(status)

	_, err := io.WriteString(w, body)
	if err != nil {
		logging.LogInfoByCtxf(ctx, "Writing response failed: %v", err)
	}
}

// writeZulipResponse writes the response in the format Zulip expects from an outgoing webhook.
func writeZulipResponse(ctx context.Context, w http.ResponseWriter, content string) {
	body, err := newZulipResponseBody(content)
	if err != nil {
		logging.LogInfoByCtxf(ctx, "Creating Zulip response failed: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_, err = w.Write(body)
	if err != nil {
		logging.LogInfoByCtxf(ctx, "Writing response failed: %v", err)
	}
}

// processMessage processes a single message. The first matching handler is
// executed. If no handler matches, chatbotinterfaces.ErrNoMatchingHandler is returned.
//
// If allowDeferred is true and the matching handler implements chatbotinterfaces.DeferredHandler,
// only the immediate response is part of the result and the final response is delivered by
// the Final function of the result.
//
// The processing is logged: started, the result of every handler checked and finished.
// The message content is not logged here, only its size.
func (c *chatbot) processMessage(ctx context.Context, message string, allowDeferred bool) (*processResult, error) {
	logging.LogInfoByCtxf(
		ctx,
		"Process message started. The message has '%d' bytes. '%d' message handlers are available.",
		len(message), len(c.handlers),
	)

	for i, handler := range c.handlers {
		// The handlers have no name. The type identifies the module processing the message.
		handlerName := fmt.Sprintf("%T", handler)

		matches, err := handler.Matches(ctx, message)
		if err != nil {
			return nil, tracederrors.TracedErrorf("Matching message handler '%s' failed: %w", handlerName, err)
		}

		if !matches {
			logging.LogInfoByCtxf(ctx, "Message handler '%s' (%d of %d) does not match.", handlerName, i+1, len(c.handlers))
			continue
		}

		deferredHandler, isDeferred := handler.(chatbotinterfaces.DeferredHandler)
		if allowDeferred && isDeferred {
			logging.LogInfoByCtxf(ctx, "Message handler '%s' (%d of %d) matches. Handle deferred started.", handlerName, i+1, len(c.handlers))

			deferred, err := deferredHandler.HandleDeferred(ctx, message)
			if err != nil {
				return nil, err
			}

			if deferred == nil || deferred.Final == nil {
				return nil, tracederrors.TracedErrorf("Message handler '%s' returned an incomplete deferred response.", handlerName)
			}

			logging.LogInfoByCtxf(ctx, "Message handler '%s' finished. The immediate response has '%d' bytes. The final response is delivered later.", handlerName, len(deferred.Immediate))
			logging.LogInfoByCtxf(ctx, "Process message finished.")

			return &processResult{Response: deferred.Immediate, Final: deferred.Final}, nil
		}

		logging.LogInfoByCtxf(ctx, "Message handler '%s' (%d of %d) matches. Handle started.", handlerName, i+1, len(c.handlers))

		response, err := handler.Handle(ctx, message)
		if err != nil {
			return nil, err
		}

		logging.LogInfoByCtxf(ctx, "Message handler '%s' finished. The response has '%d' bytes.", handlerName, len(response))
		logging.LogInfoByCtxf(ctx, "Process message finished.")

		return &processResult{Response: response}, nil
	}

	logging.LogInfoByCtxf(ctx, "Process message finished. No message handler matches.")

	return nil, tracederrors.TracedErrorf("%w", chatbotinterfaces.ErrNoMatchingHandler)
}

// startDeferred waits for the final response in the background and posts it using the Zulip API.
//
// If the final response fails, DeferredFailedResponse is posted and the details are logged.
// An empty final response is not posted.
func (c *chatbot) startDeferred(botEmail string, replyForm url.Values, final func(ctx context.Context) (string, error)) {
	c.background.Add(1)

	go func() {
		defer c.background.Done()

		ctx, cancel := context.WithTimeout(c.backgroundCtx, deferredTimeout)
		defer cancel()

		logging.LogInfoByCtxf(ctx, "Deferred response started. The final response is posted using the Zulip API.")

		content, err := final(ctx)
		if err != nil {
			logging.LogInfoByCtxf(ctx, "Deferred response failed: %v", err)
			content = DeferredFailedResponse
		}

		if strings.TrimSpace(content) == "" {
			logging.LogInfoByCtxf(ctx, "Deferred response finished. The final response is empty and not posted.")
			return
		}

		// The final response may have used up its context. Posting gets its own timeout.
		sendCtx, cancelSend := context.WithTimeout(context.WithoutCancel(ctx), zulipRequestTimeout)
		defer cancelSend()

		err = c.zulipClient.sendMessages(sendCtx, botEmail, replyForm, content)
		if err != nil {
			logging.LogInfoByCtxf(ctx, "Posting the deferred response using the Zulip API failed: %v", err)
			return
		}

		logging.LogInfoByCtxf(ctx, "Deferred response finished. The final response has '%d' bytes.", len(content))
	}()
}

// logUnmatchedRequest logs the request for debugging purposes if no handler took it.
//
// source describes where the message comes from (e.g. plain text or Zulip).
// message is the message as passed to the handlers. For Zulip requests this is the
// extracted text and not the raw JSON, so the Zulip token is never logged.
//
// Mime type and message are logged escaped (%q) so they can not forge log lines.
// The message is truncated to maxLoggedPayloadBytes.
func logUnmatchedRequest(ctx context.Context, r *http.Request, source string, message string) {
	payload := message
	truncated := false
	if len(payload) > maxLoggedPayloadBytes {
		payload = payload[:maxLoggedPayloadBytes]
		truncated = true
	}

	logging.LogInfoByCtxf(
		ctx,
		"No message handler took the request. Method: %q, path: %q, mime type: %q, source: %s, payload (%d bytes, truncated: %v): %q",
		r.Method,
		r.URL.Path,
		r.Header.Get("Content-Type"),
		source,
		len(message),
		truncated,
		payload,
	)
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

	// The message passed to the handlers. For plain text requests this is the body.
	message := string(body)
	source := "plain text"

	// Only set for Zulip requests.
	var zulipRequest *zulipPayload

	if isZulipRequest(r) {
		payload, err := parseZulipPayload(body)
		if err != nil {
			// The raw payload is not logged since it contains the Zulip token.
			status = http.StatusBadRequest
			logging.LogInfoByCtxf(ctx, "Invalid Zulip request: %v", err)
			http.Error(w, "invalid zulip payload", status)
			return
		}

		if c.zulipToken != "" && !payload.hasToken(c.zulipToken) {
			status = http.StatusUnauthorized
			logging.LogInfoByCtxf(ctx, "Zulip request of bot %q rejected: The token does not match.", payload.BotEmail)
			http.Error(w, "unauthorized", status)
			return
		}

		zulipRequest = payload
		message = payload.Data
		source = fmt.Sprintf("zulip (sender: %q, trigger: %q)", payload.Message.SenderEmail, payload.Trigger)
	}

	// Slow handlers answer at once and post the result later using the Zulip API.
	// Without the API (or if the reply target is unknown) the caller waits for the response.
	canDefer := false

	var replyForm url.Values
	if zulipRequest != nil && c.zulipClient != nil {
		replyForm, err = zulipRequest.newReplyForm()
		if err != nil {
			logging.LogInfoByCtxf(ctx, "The reply can not be posted later. The response is returned directly: %v", err)
		} else {
			canDefer = true
		}
	}

	result, err := c.processMessage(ctx, message, canDefer)
	if err != nil {
		if errors.Is(err, chatbotinterfaces.ErrNoMatchingHandler) {
			logUnmatchedRequest(ctx, r, source, message)

			status = http.StatusNotFound
			http.Error(w, chatbotinterfaces.ErrNoMatchingHandler.Error(), status)
			return
		}

		status = http.StatusInternalServerError
		logging.LogInfoByCtxf(ctx, "Processing message failed: %v", err)
		http.Error(w, "internal server error", status)
		return
	}

	if zulipRequest != nil {
		if result.Final != nil {
			c.startDeferred(zulipRequest.BotEmail, replyForm, result.Final)
		}

		writeZulipResponse(ctx, w, result.Response)
		return
	}

	writePlainText(ctx, w, status, result.Response)
}

func (c *chatbot) observeRequest(status int, duration time.Duration) {
	if !c.metrics {
		return
	}

	c.requestsTotal.WithLabelValues(strconv.Itoa(status)).Inc()
	c.requestDuration.Observe(duration.Seconds())
}

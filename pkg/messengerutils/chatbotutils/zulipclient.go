package chatbotutils

import (
	"context"
	"io"
	"maps"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

const (
	// maxZulipContentRunes is the maximum number of characters sent in one Zulip message.
	// Zulip allows 10000 characters by default. Longer responses are split.
	maxZulipContentRunes = 9000

	// zulipRequestTimeout is the timeout of a single request to the Zulip API.
	zulipRequestTimeout = 30 * time.Second
)

// zulipClient posts messages using the Zulip API.
type zulipClient struct {
	messagesUrl *url.URL
	apiKey      string
	httpClient  *http.Client
}

// newZulipClient creates a client for the Zulip server at baseUrl.
func newZulipClient(baseUrl *url.URL, apiKey string) *zulipClient {
	return &zulipClient{
		messagesUrl: baseUrl.JoinPath("api", "v1", "messages"),
		apiKey:      apiKey,
		httpClient:  &http.Client{Timeout: zulipRequestTimeout},
	}
}

// sendMessages posts content as reply using the fields of replyForm (see zulipPayload.newReplyForm).
// The bot email and the API key are used as basic auth. Long content is split into several messages.
func (z *zulipClient) sendMessages(ctx context.Context, botEmail string, replyForm url.Values, content string) error {
	for _, chunk := range splitContent(content, maxZulipContentRunes) {
		form := maps.Clone(replyForm)
		form.Set("content", chunk)

		err := z.sendMessage(ctx, botEmail, form)
		if err != nil {
			return err
		}
	}

	return nil
}

func (z *zulipClient) sendMessage(ctx context.Context, botEmail string, form url.Values) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, z.messagesUrl.String(), strings.NewReader(form.Encode()))
	if err != nil {
		return tracederrors.TracedErrorf("Create Zulip API request failed: %w", err)
	}

	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.SetBasicAuth(botEmail, z.apiKey)

	response, err := z.httpClient.Do(request)
	if err != nil {
		return tracederrors.TracedErrorf("Send message to the Zulip API '%s' failed: %w", z.messagesUrl.Redacted(), err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(response.Body, 1024))

		return tracederrors.TracedErrorf("The Zulip API '%s' answered with status '%d': %s", z.messagesUrl.Redacted(), response.StatusCode, string(body))
	}

	return nil
}

// splitContent splits content into chunks of at most maxRunes characters.
// If possible it splits after a line break.
func splitContent(content string, maxRunes int) []string {
	ret := []string{}

	runes := []rune(content)
	for len(runes) > maxRunes {
		cut := maxRunes

		for i := maxRunes - 1; i > maxRunes/2; i-- {
			if runes[i] == '\n' {
				cut = i + 1
				break
			}
		}

		ret = append(ret, string(runes[:cut]))
		runes = runes[cut:]
	}

	ret = append(ret, string(runes))

	return ret
}

package chatbotutils

import (
	"crypto/subtle"
	"encoding/json"
	"mime"
	"net/http"
	"net/url"

	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// zulipMediaType is the mime type of the Zulip outgoing webhook requests.
const zulipMediaType = "application/json"

// zulipMessage contains the parts of the Zulip message needed by the chatbot.
type zulipMessage struct {
	SenderEmail    string `json:"sender_email"`
	SenderFullName string `json:"sender_full_name"`
	Type           string `json:"type"`

	// Subject is the topic of a stream message.
	Subject string `json:"subject"`

	// DisplayRecipient is the name of the stream (a JSON string) for stream messages
	// and the list of recipients (a JSON list of objects with an id) for direct messages.
	DisplayRecipient json.RawMessage `json:"display_recipient"`
}

// zulipPayload contains the parts of the Zulip outgoing webhook payload needed by the chatbot.
type zulipPayload struct {
	// Data is the text of the message without the mention of the bot.
	Data     string       `json:"data"`
	Token    string       `json:"token"`
	BotEmail string       `json:"bot_email"`
	Trigger  string       `json:"trigger"`
	Message  zulipMessage `json:"message"`
}

// isZulipRequest returns true if the request is handled as Zulip outgoing webhook.
// This is the case for the mime type application/json.
func isZulipRequest(r *http.Request) bool {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil {
		return false
	}

	return mediaType == zulipMediaType
}

// parseZulipPayload parses the body of a Zulip outgoing webhook request.
func parseZulipPayload(body []byte) (*zulipPayload, error) {
	ret := &zulipPayload{}

	err := json.Unmarshal(body, ret)
	if err != nil {
		return nil, tracederrors.TracedErrorf("Unmarshal Zulip payload failed: %w", err)
	}

	if ret.BotEmail == "" {
		return nil, tracederrors.TracedError("Not a Zulip outgoing webhook payload: 'bot_email' is missing.")
	}

	return ret, nil
}

// hasToken compares the token of the payload with the expected token in constant time.
func (z *zulipPayload) hasToken(expected string) bool {
	return subtle.ConstantTimeCompare([]byte(z.Token), []byte(expected)) == 1
}

// newReplyForm returns the form fields of the Zulip API (without the content) to
// post a reply to the message: Same stream and topic or the same direct message recipients.
func (z *zulipPayload) newReplyForm() (url.Values, error) {
	ret := url.Values{}

	switch z.Message.Type {
	case "stream":
		var stream string
		err := json.Unmarshal(z.Message.DisplayRecipient, &stream)
		if err != nil {
			return nil, tracederrors.TracedErrorf("Unable to get the stream of the Zulip message: %w", err)
		}

		if stream == "" {
			return nil, tracederrors.TracedError("Unable to get the stream of the Zulip message: The stream is empty.")
		}

		ret.Set("type", "stream")
		ret.Set("to", stream)
		ret.Set("topic", z.Message.Subject)
	case "private", "direct":
		var recipients []struct {
			Id int `json:"id"`
		}

		err := json.Unmarshal(z.Message.DisplayRecipient, &recipients)
		if err != nil {
			return nil, tracederrors.TracedErrorf("Unable to get the recipients of the Zulip message: %w", err)
		}

		if len(recipients) == 0 {
			return nil, tracederrors.TracedError("Unable to get the recipients of the Zulip message: There are no recipients.")
		}

		ids := make([]int, 0, len(recipients))
		for _, recipient := range recipients {
			ids = append(ids, recipient.Id)
		}

		to, err := json.Marshal(ids)
		if err != nil {
			return nil, tracederrors.TracedErrorf("Marshal the recipients of the Zulip message failed: %w", err)
		}

		// "private" is accepted by all Zulip versions. Newer ones call it "direct".
		ret.Set("type", "private")
		ret.Set("to", string(to))
	default:
		return nil, tracederrors.TracedErrorf("Unsupported type '%s' of the Zulip message.", z.Message.Type)
	}

	return ret, nil
}

// newZulipResponseBody returns the JSON body Zulip posts as reply of the bot.
// An empty content results in "no reply required".
func newZulipResponseBody(content string) ([]byte, error) {
	var toMarshal map[string]any
	if content == "" {
		toMarshal = map[string]any{"response_not_required": true}
	} else {
		toMarshal = map[string]any{"content": content}
	}

	ret, err := json.Marshal(toMarshal)
	if err != nil {
		return nil, tracederrors.TracedErrorf("Marshal Zulip response failed: %w", err)
	}

	return ret, nil
}

package chatbotmessagehandler

import (
	"context"
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/aiutils/ollamautils"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotmessagehandler/chatbotmessagehandleroptions"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// OllamaThinkingResponse is the immediate response of the ollama prompt handler
// while the LLM is working (see chatbotinterfaces.DeferredHandler).
const OllamaThinkingResponse = "thinking..."

type ollamaPromptHandler struct {
	baseUrl   string
	apiKey    string
	modelName string
}

var _ chatbotinterfaces.CommandDescriber = &ollamaPromptHandler{}
var _ chatbotinterfaces.DeferredHandler = &ollamaPromptHandler{}

// NewOllamaPromptHandler returns a handler which sends the message as prompt to
// ollama and responds with the response of the LLM.
//
// Match strictness: catch-all. Every message matches except blank messages
// (empty or only whitespace). The handler must therefore be the last one in the
// list of message handlers, since it takes everything the handlers in front did not take.
//
// LLMs can be slow. The handler implements chatbotinterfaces.DeferredHandler: If the
// message source can receive an answer later (Zulip with the Zulip API configured) the
// immediate response is OllamaThinkingResponse and the response of the LLM follows.
// Otherwise the caller waits for the response of the LLM.
//
// It returns an error if options.BaseUrl is not set.
func NewOllamaPromptHandler(options *chatbotmessagehandleroptions.NewOllamaPromptHandlerOptions) (chatbotinterfaces.MessageHandler, error) {
	baseUrl, err := options.GetBaseUrl()
	if err != nil {
		return nil, err
	}

	ret := &ollamaPromptHandler{
		baseUrl:   baseUrl,
		apiKey:    options.GetApiKey(),
		modelName: options.GetModelName(),
	}

	return ret, nil
}

func (o *ollamaPromptHandler) Matches(ctx context.Context, message string) (bool, error) {
	ret := strings.TrimSpace(message) != ""

	return ret, nil
}

func (o *ollamaPromptHandler) Commands() []chatbotinterfaces.CommandDescription {
	return []chatbotinterfaces.CommandDescription{
		{
			Triggers:    []string{"any other message"},
			Description: "Sends the message as prompt to ollama and responds with the answer of the LLM.",
		},
	}
}

// Handle must only be called after Matches returned true. Otherwise an error
// wrapping chatbotinterfaces.ErrNoMatchingHandler is returned.
//
// It waits for the response of the LLM.
// Only the size of the prompt is logged, not its content.
func (o *ollamaPromptHandler) Handle(ctx context.Context, message string) (string, error) {
	err := o.checkMatches(ctx, message)
	if err != nil {
		return "", err
	}

	logging.LogInfoByCtxf(ctx, "Send prompt to ollama started. The prompt has '%d' bytes.", len(message))

	ret, err := ollamautils.SendPrompt(
		ctx,
		message,
		&ollamautils.PromptOptions{
			BaseUrl:   o.baseUrl,
			ApiKey:    o.apiKey,
			ModelName: o.modelName,
		},
	)
	if err != nil {
		return "", err
	}

	logging.LogInfoByCtxf(ctx, "Send prompt to ollama finished. The response has '%d' bytes.", len(ret))

	return ret, nil
}

// HandleDeferred must only be called after Matches returned true. Otherwise an error
// wrapping chatbotinterfaces.ErrNoMatchingHandler is returned.
//
// The immediate response is OllamaThinkingResponse. The final response is the
// response of the LLM.
func (o *ollamaPromptHandler) HandleDeferred(ctx context.Context, message string) (*chatbotinterfaces.DeferredResponse, error) {
	err := o.checkMatches(ctx, message)
	if err != nil {
		return nil, err
	}

	ret := &chatbotinterfaces.DeferredResponse{
		Immediate: OllamaThinkingResponse,
		Final: func(finalCtx context.Context) (string, error) {
			// The ctx of HandleDeferred ends with the request and must not be used here.
			return o.Handle(finalCtx, message)
		},
	}

	return ret, nil
}

func (o *ollamaPromptHandler) checkMatches(ctx context.Context, message string) error {
	matches, err := o.Matches(ctx, message)
	if err != nil {
		return err
	}

	if !matches {
		return tracederrors.TracedErrorf("%w: ollama-prompt handler does not match a blank message.", chatbotinterfaces.ErrNoMatchingHandler)
	}

	return nil
}

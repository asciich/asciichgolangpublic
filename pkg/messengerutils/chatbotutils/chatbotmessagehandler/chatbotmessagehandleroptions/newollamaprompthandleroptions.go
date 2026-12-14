package chatbotmessagehandleroptions

import (
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// NewOllamaPromptHandlerOptions are the options for chatbotmessagehandler.NewOllamaPromptHandler.
// The getters are safe to call on a nil receiver.
type NewOllamaPromptHandlerOptions struct {
	// BaseUrl is the URL of the ollama server. Required.
	// It must already be resolved and validated (e.g. using ollamautils.GetBaseUrl).
	BaseUrl string

	// ApiKey is sent as 'Authorization: Bearer' header if set. Default is empty.
	ApiKey string

	// ModelName is the name of the LLM model to use.
	// If empty the default of ollamautils is used.
	ModelName string
}

// GetBaseUrl returns the stripped base URL.
// It returns an error if the options are nil or no base URL is set.
func (n *NewOllamaPromptHandlerOptions) GetBaseUrl() (string, error) {
	if n == nil {
		return "", tracederrors.TracedErrorNil("options")
	}

	ret := strings.TrimSpace(n.BaseUrl)
	if ret == "" {
		return "", tracederrors.TracedErrorEmptyString("BaseUrl")
	}

	return ret, nil
}

// GetApiKey returns the API key. It is empty if none is set.
func (n *NewOllamaPromptHandlerOptions) GetApiKey() string {
	if n == nil {
		return ""
	}

	return n.ApiKey
}

// GetModelName returns the stripped model name. It is empty if none is set.
func (n *NewOllamaPromptHandlerOptions) GetModelName() string {
	if n == nil {
		return ""
	}

	ret := strings.TrimSpace(n.ModelName)

	return ret
}

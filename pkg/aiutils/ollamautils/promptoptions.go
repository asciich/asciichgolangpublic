package ollamautils

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/aiutils/openaiutils"
	"github.com/asciich/asciichgolangpublic/pkg/checksumutils"
	"github.com/asciich/asciichgolangpublic/pkg/datatypes/slicesutils"
	"github.com/asciich/asciichgolangpublic/pkg/encodingutils/base64utils"
	"github.com/asciich/asciichgolangpublic/pkg/environmentvariables"
	"github.com/asciich/asciichgolangpublic/pkg/filesutils/nativefiles"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
	"github.com/asciich/asciichgolangpublic/pkg/urlsutils"
	"github.com/asciich/asciichgolangpublic/pkg/urlsutils/urlsoptions"
)

type PromptOptions struct {
	// BaseUrl is the already parsed base URL of the ollama server, e.g. 'http://localhost:11434'.
	// If empty, the defaults of GetUrlParseOptions() are used.
	BaseUrl string

	// ApiKey is an optional API key sent as 'Authorization: Bearer <ApiKey>' header.
	// If empty, no authorization header is sent.
	ApiKey string

	// Name of the model to use
	ModelName string

	// File paths to images/ pictures to embed into the request.
	ImagePaths []string

	// An optional system prompt that sets the behavior, persona, or context of the model before the conversation starts.
	System string
}

// GetUrlParseOptions returns the ParseOptions used to parse ollama base URLs.
//
// Missing scheme defaults to 'http', missing hostname to 'localhost' and
// missing port to the default ollama port (see GetDefaultPort).
func GetUrlParseOptions() *urlsoptions.ParseOptions {
	return &urlsoptions.ParseOptions{
		DefaultScheme: "http",
		DefaultHost:   "localhost",
		DefaultPort:   GetDefaultPort(),
	}
}

// GetBaseUrl resolves the ollama base URL in the precedence used by the
// send-prompt command: the given host (e.g. from the '--host' flag) has
// precedence over the OPENAI_BASE_URL environment variable.
//
// An empty string is returned if neither is set. In that case SendPrompt
// falls back to the defaults of GetUrlParseOptions(), resulting in
// 'http://localhost:<default port>'.
func GetBaseUrl(ctx context.Context, host string) (string, error) {
	if host != "" {
		return host, nil
	}

	envValue, err := environmentvariables.GetEnvValueAsString(ctx, openaiutils.OPENAI_BASE_URL_ENV_VAR, true)
	if err != nil {
		return "", err
	}

	return envValue, nil
}

func (p *PromptOptions) GetDeepCopy() *PromptOptions {
	copy := new(PromptOptions)

	*copy = *p

	if p.ImagePaths != nil {
		copy.ImagePaths = slicesutils.GetDeepCopyOfStringsSlice(p.ImagePaths)
	}

	return copy
}

func (p *PromptOptions) GetGenerateUrl(ctx context.Context) (string, error) {
	// Parsing applies the defaults of GetUrlParseOptions() to missing scheme,
	// host and port. Explicit values are never overridden. If BaseUrl is empty
	// the parsing results in 'http://localhost:<default port>'.
	baseUrl, err := urlsutils.ParseUrlAsString(ctx, p.BaseUrl, GetUrlParseOptions())
	if err != nil {
		return "", err
	}

	ret, err := urlsutils.SetPath(baseUrl, "/api/generate")
	if err != nil {
		return "", err
	}

	logging.LogInfoByCtxf(ctx, "Generate URL is %s .", ret)

	return ret, nil
}

func (p *PromptOptions) GetModelNameOrDefault(ctx context.Context) (string, error) {
	if p.ModelName == "" {
		modelName := GetFastModelName()
		logging.LogInfoByCtxf(ctx, "Model name is not explicitly set. Use default ollama model name '%s'.", modelName)
		return modelName, nil
	}

	modelName := p.ModelName
	logging.LogInfoByCtxf(ctx, "Use explicit set ollama model name: '%s'.", modelName)
	return modelName, nil
}

func (p *PromptOptions) GetImagesAsBase64Slice(ctx context.Context) ([]string, error) {
	if len(p.ImagePaths) == 0 {
		return nil, tracederrors.TracedError("No ImagePaths set to encode")
	}

	logging.LogInfoByCtxf(ctx, "Encode prompt image data into base64 slice started.")

	images := []string{}
	for _, ipath := range p.ImagePaths {
		data, err := nativefiles.ReadAsBytes(ctx, ipath)
		if err != nil {
			return nil, err
		}

		encoded, err := base64utils.EncodeBytesAsString(data)
		if err != nil {
			return nil, err
		}

		images = append(images, encoded)

		sha256 := checksumutils.GetSha256SumFromBytes(data)
		logging.LogInfoByCtxf(ctx, "Appended image '%s' with sha256sum '%s' to prompt request.", ipath, sha256)
	}

	logging.LogInfoByCtxf(ctx, "Encode prompt image data into base64 slice finished.")

	return images, nil
}

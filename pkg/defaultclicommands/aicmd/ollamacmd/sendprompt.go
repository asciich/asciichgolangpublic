package ollamacmd

import (
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/aiutils/ollamautils"
	"github.com/asciich/asciichgolangpublic/pkg/aiutils/openaiutils"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/environmentvariables"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
	"github.com/asciich/asciichgolangpublic/pkg/terminalutils"
	"github.com/asciich/asciichgolangpublic/pkg/urlsutils"
)

func NewSendPromptCmd() *cobra.Command {
	const short = "Send a prompt to a running ollama instance and return the response. The prompt is read from stdin."

	cmd := &cobra.Command{
		Use:   "send-prompt",
		Short: short,
		Long: short + `

Reads the API key from the '` + openaiutils.OPENAI_API_KEY_ENV_VAR + `' env var. If set it is sent
as 'Authorization: Bearer' header. The ollama server can be specified via '--host' or the
'` + openaiutils.OPENAI_BASE_URL_ENV_VAR + `' env var. Missing scheme defaults to 'http', missing
hostname to 'localhost' and missing port to the default ollama port.

Usage:
    ` + os.Args[0] + ` ai ollama send-prompt

Usage example:
    echo "What is the capital of Switzerland?" | ` + os.Args[0] + ` ai ollama send-prompt --verbose --model TinyLlama --host ollama.example.com:12345
`,

		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			if mustutils.Must(terminalutils.IsInteractive()) {
				logging.LogInfoByCtxf(ctx, "Enter your prompt now and press CTRL+D to send it.")
			}
			
			prompt, err := io.ReadAll(os.Stdin)
			if err != nil {
				logging.LogFatalWithTracef("Failed to read prompt from stdin: %v", err)
			}

			if len(prompt) == 0 {
				logging.LogFatal("Empty prompt read from stdin")
			}

			model, err := cmd.Flags().GetString("model")
			if err != nil {
				logging.LogGoErrorFatal(err)
			}

			imagePaths, err := cmd.Flags().GetStringArray("image")
			if err != nil {
				logging.LogGoErrorFatal(err)
			}

			host, err := cmd.Flags().GetString("host")
			if err != nil {
				logging.LogGoErrorFatal(err)
			}

			baseUrl := mustutils.Must(ollamautils.GetBaseUrl(ctx, host))

			// Validate the resolved base URL early, so invalid input fails before the prompt is sent.
			mustutils.Must(urlsutils.ParseUrlAsString(ctx, baseUrl, ollamautils.GetUrlParseOptions()))

			apiKey := mustutils.Must(environmentvariables.GetEnvValueAsString(ctx, openaiutils.OPENAI_API_KEY_ENV_VAR, true))

			response := mustutils.Must(ollamautils.SendPrompt(
				ctx, string(prompt),
				&ollamautils.PromptOptions{
					BaseUrl:    baseUrl,
					ApiKey:     apiKey,
					ModelName:  model,
					ImagePaths: imagePaths,
				}),
			)
			fmt.Println(response)

			logging.LogGoodByCtxf(ctx, "Sending prompt to ollama and print response finished.")
		},
	}

	cmd.Flags().String("host", "", fmt.Sprintf(
		"Host of the ollama server to send the prompt to, e.g. 'localhost:11434'. Missing scheme defaults to 'http', missing hostname to 'localhost' and missing port to '%d'. Can also be read from the '%s' env var.",
		ollamautils.GetDefaultPort(),
		openaiutils.OPENAI_BASE_URL_ENV_VAR,
	))

	cmd.Flags().String("model", "", fmt.Sprintf(
		"Name of the LLM model to use. For a fast response use '%s'. For a good balanced response in quality and speed use '%s'.",
		ollamautils.GetFastModelName(),
		ollamautils.GetModerateSpeedModelName(),
	))

	cmd.Flags().StringArray("image", []string{}, "Images to send as part of the prompt. This implies a model able to process images is used like '"+ollamautils.GetImageProcessingModelName()+"'.")

	return cmd
}

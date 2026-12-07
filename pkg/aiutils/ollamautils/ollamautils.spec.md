# ollamautils specifications

These are the specifications for the [`ollamautils` package](README.md).

This document extends the [AGENTS.md](/AGENTS.md).

## SendPrompt

- `SendPrompt(ctx, prompt, options)` sends a single prompt (no conversation) to the ollama `/api/generate` endpoint and returns the complete response.
- The target server is taken from `PromptOptions.BaseUrl`:
    - `BaseUrl` is parsed with `urlsutils.ParseUrlAsString(ctx, BaseUrl, GetUrlParseOptions())`. Missing scheme defaults to `http`, missing hostname to `localhost` and missing port to the default ollama port. Explicit values are never overridden.
    - An empty `BaseUrl` therefore results in `http://localhost:<default port>`.
    - The path of `BaseUrl` (e.g. `/v1`) is replaced: The request always goes to `<BaseUrlWithoutPath>/api/generate`.
    - `http://` and `https://` are kept as given.
- `PromptOptions.ApiKey` is optional. If set, the request contains an `Authorization: Bearer <ApiKey>` header. The API key is never logged.
- A non-2xx http response returns a traced error containing the status code. The response body is not required.
- `GetUrlParseOptions()` returns the `urlsoptions.ParseOptions` with the defaults described above. The same options are used to parse `--host` and `OPENAI_BASE_URL` input in the CLI.
- `GetBaseUrl(ctx, host)` implements the resolution order of the CLI: the given host (e.g. from the `--host` flag) has precedence over the `OPENAI_BASE_URL` environment variable. An empty string is returned if neither is set.

## Implementation

- To run Ollama:
    - `RunCpuOnly(ctx context.Context) error` runs ollama in docker with CPU support only.
    - `RunGPUNvidia(ctx context.Context) error` runs ollama in docker with nvidia GPU support.
    - `RunGPUAmd(ctx context.Context) error` runs ollama in docker with amd GPU support.
        - Uses the dedicated `ollama/ollama:rocm` image for ROCm/AMD support, whereas all other run commands use the default `ollama/ollama` image.
    - `RunGPU(ctx context.Context) error` runs in docker with autodetected GPU support.
        - If no GPU detected return an error. Falling back to CPU is no option.
    - All run commands use the same volume mount `ollama:/root/.ollama`.
    - Default context lenght to use is `OLLAMA_CONTEXT_LENGTH=32768`. But this must be adjustable by a parameter.
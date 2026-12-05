# ollamacmd

[Ollama](https://ollama.com/) related commands.

## Specifications

For specifications see [ollamacmd.spec.md](ollamacmd.spec.md)

## Commands

### `send-prompt`

Send a prompt to a running ollama instance and return the response. The prompt is read from stdin.

```
Usage:
    <command> ai ollama send-prompt

Usage example:
    echo "What is the capital of Switzerland?" | <command> ai ollama send-prompt --verbose --model TinyLlama --host ollama.example.com:12345
```

Reads the API key from the `OPENAI_API_KEY` env var. If set it is sent as `Authorization: Bearer` header. The API key is never logged.

The ollama server can be specified via `--host` or the `OPENAI_BASE_URL` env var (`--host` wins). A path in the URL (e.g. `/v1`) is replaced, the request always goes to `/api/generate`. `http://` and `https://` are kept as given. Missing parts are filled by the defaults of `ollamautils.GetUrlParseOptions()`: missing scheme defaults to `http`, missing hostname to `localhost` and missing port to the default ollama port (see `ai ollama default-port`).

Flags:
- `--host` - Host of the ollama server to send the prompt to, e.g. `localhost:11434`. Missing scheme defaults to `http`, missing hostname to `localhost` and missing port to `11434`. Can also be read from the `OPENAI_BASE_URL` env var.
- `--model` - Name of the LLM model to use. For a fast response use `TinyLlama`. For a good balanced response in quality and speed use `Mistral`.
- `--image` - Images to send as part of the prompt. This implies a model able to process images is used like `llava-llama3:8b`.

### `default-port`

Outputs the default port used to serve ollama.

```
Usage:
    <command> ai ollama default-port
```

### `describe-image`

Uses an llm to describe whats shown on the given image.

```
Usage:
    <command> ai ollama describe-image <image path>
```

Flags:
- `--model` - LLM model used to describe the image (default: `llava-llama3:8b`).

### `ocr`

Uses an llm to detect the characters shown in the image. OCR means 'Optical Character Recognition'.

```
Usage:
    <command> ai ollama ocr <image path>
```

Flags:
- `--model` - LLM model used to detect the characters in the image (default: `deepseek-ocr`).

### `run-cpu-only`

Runs ollama in a docker container with CPU support only.

```
Usage:
    <command> ai ollama run-cpu-only
```

### `run-gpu`

Runs ollama in a docker container with autodetected GPU support.

```
Usage:
    <command> ai ollama run-gpu
```

### `run-mcp-agent`

Runs an MCP agent on top of ollama.

```
Usage:
    <command> ai ollama run-mcp-agent
```

### `run-proxy`

Runs the ollama proxy.

```
Usage:
    <command> ai ollama run-proxy
```

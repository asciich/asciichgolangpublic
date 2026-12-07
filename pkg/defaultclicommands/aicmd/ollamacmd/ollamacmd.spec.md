# ollamacmd specifications

These are the specifications for the [`ollamacmd` package](README.md).

This document extends the parent specifications [defaultclicommands.spec.md](../../defaultclicommands.spec.md).

### Design decisions (binding, do not re-discuss)

- **Scope:** Only `send-prompt` gains `--host` and the env var handling. `describe-image` and `ocr` keep their current behavior.
- **Where logic lives:**
    - Parsing the host with `urlsutils.ParseUrlAsString` and reading the env vars in `Run` is *wiring*, not additional logic. It is explicitly allowed.
    - The defaults live in the library, so they are defined once: `ollamautils.GetUrlParseOptions()` returns
      `urlsoptions.ParseOptions{DefaultScheme: "http", DefaultHost: "localhost", DefaultPort: GetDefaultPort()}`.
- **Resolution order for the host:** `--host` > env `OPENAI_BASE_URL` > empty (which results in `http://localhost:<defaultPort>`).
- **Library API (`ollamautils.PromptOptions`):**
    - `Hostname` and `Port` are removed. Nothing in the repo uses them.
    - New field `BaseUrl string`: the already parsed base URL, e.g. `http://localhost:11434`. If empty, the defaults of `GetUrlParseOptions()` are used.
    - New field `ApiKey string`.
    - `GetGenerateUrl` parses `BaseUrl` with `urlsutils`, then calls `urlsutils.SetPath(..., "/api/generate")`. No `fmt.Sprintf` URLs.
- **Path:** A path in `--host` or `OPENAI_BASE_URL` (e.g. `/v1`) is replaced. The endpoint is always `/api/generate`.
- **Scheme:** `http://` and `https://` are kept as given. The default is `http`.
- **API key:** `Run` reads `OPENAI_API_KEY` and passes it in `PromptOptions.ApiKey`. If it is not empty, `SendPrompt` sends `Authorization: Bearer <key>`. The key is never logged.
- **HTTP status:** A non-2xx response returns a traced error with the status code. The body is not required.

### Acceptance table (default port 11434, no env vars set)

| `--host`                         | Generate URL                                    |
|----------------------------------|-------------------------------------------------|
| _(not set)_                      | `http://localhost:11434/api/generate`           |
| `localhost`                      | `http://localhost:11434/api/generate`           |
| `localhost:443`                  | `http://localhost:443/api/generate`             |
| `ollama.example.com`             | `http://ollama.example.com:11434/api/generate`  |
| `ollama.example.com:12345`       | `http://ollama.example.com:12345/api/generate`  |
| `http://ollama.example.com`      | `http://ollama.example.com:11434/api/generate`  |
| `https://ollama.example.com:8443`| `https://ollama.example.com:8443/api/generate`  |
| env `OPENAI_BASE_URL=http://h:1/v1`, `--host` not set | `http://h:1/api/generate`  |
| `--host a`, env `OPENAI_BASE_URL=http://b` | `http://a:11434/api/generate`         |

### Definition of done

1. `ollamautils`: new fields, `GetUrlParseOptions`, the new `GetGenerateUrl` and the auth header, with tests in `package ollamautils_test` (`t.Setenv` for the env cases, `httptest.Server` for the header).
2. `ollamacmd/sendprompt.go`: `--host` flag (description lists the defaults) and a Long usage example.
3. `ollamacmd/README.md` created, plus links to the spec.
4. `go build ./... && go test ./pkg/aiutils/... ./pkg/defaultclicommands/...` is green.

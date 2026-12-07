# urlsutils specifications

These are the specifications for the [`urlsutils` package](README.md).

This document extends the [AGENTS.md](/AGENTS.md).

## Specifications

- The `ParseUrl(ctx context.Context, toParse string, options *ParseOptions) (*url.URL, error)` parses a string as URL. Depending on the default options even an empty string is accepted:
    - `localhost` becomes `https://localhost` as HTTPS is the default.
    - `http://localhost` stays `http://localhost`.
    - If a default port is given in the `ParseOptions` `http://localhost` becomes `http://localhost:<defaultPort>`.
- The `ParseUrlAsString(ctx context.Context, toParse string, options *ParseOptions) (string, error)` performs the `ParseUrl` but additionally returns the URL directly as string.

### Options

| Option          | Type     | Meaning                                  | Zero value = "not set" |
|-----------------|----------|------------------------------------------|------------------------|
| `DefaultScheme` | `string` | Scheme used if the input has none        | `""`                   |
| `DefaultHost`   | `string` | Hostname used if the input has none      | `""`                   |
| `DefaultPort`   | `int`    | Port used if the input has none          | `0`                    |

A `nil` `options` behaves like an empty `ParseOptions{}`.

### Rules

1. **Scheme:** If the input has no scheme, `DefaultScheme` is used. An explicit scheme is never overridden.
2. **Host:** If the input has no hostname, `DefaultHost` is used. An explicit hostname is never overridden.
3. **Port:** If the resulting URL has no port, `DefaultPort` is added. This also applies when the scheme is given explicitly. An explicit port is never overridden.
4. **Everything else is preserved:** userinfo, path, query and fragment are kept as given.
5. Leading and trailing whitespace is trimmed before parsing.
6. A default that is not set (`""` or `0`) is never added.
7. If the input is empty and no `DefaultHost` is set, `ErrEmptyURL` is returned.
8. If no scheme can be determined (neither input nor `DefaultScheme`), `ErrMissingScheme` is returned.
9. If no hostname can be determined (neither input nor `DefaultHost`), `ErrMissingHost` is returned.
10. Ports (in the input and `DefaultPort`) must be in the range 1-65535, otherwise `ErrInvalidPort` is returned.
11. IPv6 addresses must be written in brackets (`[::1]`) in the input and are validated.
12. An input without scheme and without leading `//` is interpreted as `<host>[:<port>][/<path>]`. `docs/page` is therefore host `docs` with path `/page`.
13. If `ctx` is already cancelled, the error of `ctx` is returned.
14. `ParseUrlAsString` follows exactly the same rules and returns the same errors as `ParseUrl`:
    - On success the returned string is identical to `ParseUrl(...).String()`. Userinfo (including a password) is part of the string.
    - On error an empty string is returned.

### Examples

#### A) `ParseOptions{DefaultScheme: "https", DefaultHost: "localhost"}`

| Input                          | Result                             | Applied default       |
|--------------------------------|------------------------------------|-----------------------|
| `` (empty string)              | `https://localhost`                | scheme, host          |
| `localhost`                    | `https://localhost`                | scheme                |
| `example.com`                  | `https://example.com`              | scheme                |
| `http://localhost`             | `http://localhost`                 | none                  |
| `/api/v1`                      | `https://localhost/api/v1`         | scheme, host          |
| `//example.com`                | `https://example.com`              | scheme                |
| `example.com:8080`             | `https://example.com:8080`         | scheme                |
| `example.com/docs?q=go#top`    | `https://example.com/docs?q=go#top`| scheme                |
| `[::1]/health`                 | `https://[::1]/health`             | scheme                |

#### B) `ParseOptions{DefaultScheme: "http", DefaultHost: "example.org", DefaultPort: 8080}`

| Input                          | Result                             | Applied default       |
|--------------------------------|------------------------------------|-----------------------|
| `` (empty string)              | `http://example.org:8080`          | scheme, host, port    |
| `localhost`                    | `http://localhost:8080`            | scheme, port          |
| `http://localhost`             | `http://localhost:8080`            | port                  |
| `https://localhost`            | `https://localhost:8080`           | port                  |
| `localhost:3000`               | `http://localhost:3000`            | scheme                |
| `https://localhost:9443/x`     | `https://localhost:9443/x`         | none                  |
| `:3000`                        | `http://example.org:3000`          | scheme, host          |
| `/status`                      | `http://example.org:8080/status`   | scheme, host, port    |
| `[::1]`                        | `http://[::1]:8080`                | scheme, port          |

#### C) `ParseOptions{DefaultPort: 8443}` (only the port is set)

| Input                          | Result                             |
|--------------------------------|------------------------------------|
| `https://example.com`          | `https://example.com:8443`         |
| `https://example.com:443`      | `https://example.com:443`          |
| `` (empty string)              | error (`ErrEmptyURL`)              |

#### D) `nil` options or `ParseOptions{}` (no defaults)

| Input                          | Result                             |
|--------------------------------|------------------------------------|
| `https://example.com`          | `https://example.com`              |
| `` (empty string)              | error (`ErrEmptyURL`)              |
| `localhost`                    | error (`ErrMissingScheme`)         |
| `https:///path`                | error (`ErrMissingHost`)           |
| `http://exa mple.com`          | error (invalid host)               |

#### E) `ParseUrlAsString` with `ParseOptions{DefaultScheme: "https", DefaultHost: "localhost", DefaultPort: 8443}`

| Input                          | Returned string                    | Returned error     |
|--------------------------------|------------------------------------|--------------------|
| `` (empty string)              | `https://localhost:8443`           | `nil`              |
| `/api/v1`                      | `https://localhost:8443/api/v1`    | `nil`              |
| `http://example.com:3000/x`    | `http://example.com:3000/x`        | `nil`              |
| `example.com:99999`            | `` (empty string)                  | `ErrInvalidPort`   |

### Errors

| Situation                                      | Error                        |
|------------------------------------------------|------------------------------|
| Empty input and no default host                | `ErrEmptyURL`                |
| No scheme in input and no default scheme       | `ErrMissingScheme`           |
| No host in input and no default host           | `ErrMissingHost`             |
| Port not in range 1-65535                      | `ErrInvalidPort`             |
| Input cannot be parsed                         | wrapped `*url.Error`         |
| Context cancelled or expired                   | wrapped `ctx.Err()`          |

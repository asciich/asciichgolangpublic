# logreceiverutils

Provides the functionality to act as log receiver.
Both TCP and UDP are supported.

The format of every received log is detected automatically:

1. RFC5424 (parsed by [`rfc5424utils`](../rfc5424utils/README.md))
2. RFC3164 (parsed by [`rfc3164utils`](../rfc3164utils/README.md))
3. Anything else is kept as format `unknown`. No received log is dropped because of an unknown format.

Every log is converted into a [`loggeneric.Log`](../loggeneric/README.md) and written as one json object per line.
Every line contains the field `"received_log": true`, so received logs can be distinguished from other json logs written to the same output.

## Functions

- `ReceiveTcpAsJsonLinesIoReader(ctx, port)`: Listens on a TCP port and returns an `io.Reader` providing the received logs as json lines.
    - Octet counting and newline delimited framing are both supported and detected per frame.
    - Multiple connections are handled concurrently.
- `ReceiveUdpAsJsonLinesIoReader(ctx, port)`: Same for UDP. Every datagram is one log.
- `ParseLog(line)`: Parses one log line and detects the format.
- `CopyJsonLines(ctx, writer, readers...)`: Copies the lines of multiple readers (e.g. TCP and UDP) to one writer. Lines are never mixed.

When the context is done the listeners are closed and the readers return `io.EOF`.

## Example output

One log as written by the receiver (formatted over multiple lines for readability, in reality it is one single line):

```json
{
  "received_log": true,
  "received_at": "2026-12-25T23:20:01.512345678+01:00",
  "format": "rfc5424",
  "proto": "tcp",
  "src": "192.168.1.10",
  "facility": 1,
  "severity": 6,
  "severity_name": "info",
  "level": "info",
  "device_ts": "2026-12-25T23:20:01+01:00",
  "host": "ds-muehlacker",
  "app": "Connection",
  "procid": "4321",
  "msg": "User [admin] logged in via [SSH].",
  "raw": "<14>1 2026-12-25T23:20:01+01:00 ds-muehlacker Connection 4321 - - User [admin] logged in via [SSH]."
}
```

## Limits

- UDP has no delivery guarantee. If the reader is not read fast enough, the operating system drops datagrams.
- A TCP line which does not start with `<` or a digit is treated as newline delimited frame. A line starting with a digit is treated as octet counted frame and closes the connection if the count is invalid.
- There is no authentication and no TLS. Only use the receiver in trusted networks.

## Examples

- [Example_ParseLog_test.go](Example_ParseLog_test.go)

## CLI

The receiver is available as the `log-receiver run` command, see the `logreceivercmd` package:

```bash
asciichgolangpublic logging log-receiver run --tcp-port 1514 --udp-port 1514
```

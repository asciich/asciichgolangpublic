# loggeneric

Generic log specific implementations.

## Log

The `Log` struct is the generic representation of one log entry.
It is produced by [`rfc5424utils`](../rfc5424utils/README.md), [`rfc3164utils`](../rfc3164utils/README.md) and [`logreceiverutils`](../logreceiverutils/README.md).

`Log.ToJsonLine()` returns the log as exactly one line of json (including the trailing newline).

| JSON field | Description |
|---|---|
| `received_log` | Always `true` for received logs. Distinguishes them from other json logs written to the same output. |
| `received_at` | Time the log was received. |
| `format` | `rfc5424`, `rfc3164` or `unknown`. |
| `proto` | `tcp` or `udp`. |
| `src` | Address of the sender. |
| `facility`, `severity`, `severity_name`, `level` | Decoded syslog priority. `level` is one of `critical`, `error`, `warning`, `info`, `debug`. |
| `device_ts` | Timestamp as written by the sending device. |
| `host`, `app`, `procid`, `msgid` | Header fields. Not set if the sender used `-` or the format has no such field. |
| `sd` | RFC5424 structured data. |
| `msg` | The free text part of the log. |
| `raw` | The complete log line as received. |

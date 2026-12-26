# rfc5424utils

Handle logs in RFC5424 format (the "IETF" syslog format).

`Parse` converts a log line into a [`loggeneric.Log`](../loggeneric/README.md).
If the line is not in RFC5424 format an error wrapping `ErrNotRfc5424` is returned.

The counterpart for the older BSD format is [`rfc3164utils`](../rfc3164utils/README.md).
Both are used by [`logreceiverutils`](../logreceiverutils/README.md) which detects the format automatically.

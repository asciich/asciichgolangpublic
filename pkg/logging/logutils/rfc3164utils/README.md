# rfc3164utils

Handle logs in RFC3164 format (the "BSD" syslog format).

`Parse` converts a log line into a [`loggeneric.Log`](../loggeneric/README.md).
If the line is not in RFC3164 format an error wrapping `ErrNotRfc3164` is returned.

Since the RFC3164 timestamp has no year and no timezone it is only kept as string in `DeviceTimestamp`.

The counterpart for the modern format is [`rfc5424utils`](../rfc5424utils/README.md).
Both are used by [`logreceiverutils`](../logreceiverutils/README.md) which detects the format automatically.

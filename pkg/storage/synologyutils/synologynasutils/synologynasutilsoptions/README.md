# synologynasutilsoptions

Options used by the [synologynasutils](../README.md) package.

- `ConnectionOptions`: Options to establish the connection to the NAS.
    - `Insecure`: Skip the TLS certificate verification.
    - `Session`: Session type used to log in (`SessionCore` or `SessionFileStation`). If empty the session type is detected automatically.

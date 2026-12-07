# tailscalecmd specifications

These are the specifications for the [`tailscalecmd` package](README.md).

This document extends the parent specifications [defaultclicommands.spec.md](../../../defaultclicommands.spec.md).

## Implementation

- The `examplewebserver` startes built in example webserver connected to the tailscale network.
    - The preaut key can be specified:
        - As environment variable.
        - As file while the corresponding environment variable must be set to the path of the file.

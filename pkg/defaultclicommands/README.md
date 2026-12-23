# default cli commands

Can be used to add default commands to your cobra CLI.

## Global flags

`AddDefaultCommands` adds these persistent flags to the root command:

- `--verbose`: enable verbose output.
- `--log-json`: write all logs as JSON lines (one JSON object per line) to `stderr`. See the [logging](../logging/README.md) package for the format.

```bash
my-cli --log-json files mkdir /tmp/test
```

The JSON logging can also be enabled by the environment variable `LOG_FORMAT`, which is handy in containers:

```bash
LOG_FORMAT=json my-cli files mkdir /tmp/test
```

Supported values are `json` and `text`. Any other value makes the command fail.

## Specifications

For specifications see [defaultclicommands.spec.md](defaultclicommands.spec.md)

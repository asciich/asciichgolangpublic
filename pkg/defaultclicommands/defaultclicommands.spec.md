# defaultclicommands specifications

These are the specifications for the [`defaultclicommands` package](README.md).

This document extends the [AGENTS.md](/AGENTS.md).

##  Implementation

- This package and all its subpackages are meant to wire up the commands with the actual implementation.
    - Do not add additional functions or logic in the `defaultclicommands` package or its subpackages.
    - If functionality is missing add the implementation at the corresponding subpackage of `pkg`.
- Add a usage example in the `Long` description for every `cobra.Command`.
    - Begin the `Long` description by reusing the `short` one:
        - Example:
            ```golang
            func NewConcatFilesToKnowledgeFileCmd() *cobra.Command {
                const short = "Concat files in a directory to one knowledge file."

                cmd := &cobra.Command{
                    Use:   "concat-files-to-knowledge-file",
                    Short: short,
                    Long: short + `

            [Additional description, links, hints]

            Usage example:
                ` + os.Args[0] + ` ai concat-files-to-knowledge-file --verbose [toplevel dir with knowledgefiles] > documentation.markdown

            [Additional Usage examples]
            `,
                    Run: func(cmd *cobra.Command, args []string) {
                        // ...
                    },
                }

                return cmd
            }
            ```

## Global flags

`AddDefaultCommands` adds the following persistent flags to the given root command. They are available for every command below the root command, also for the commands which are not part of this package:

| Flag | Default | Description |
|---|---|---|
| `--verbose` | `false` | Enable verbose output. Read by the commands with `contextutils.GetVerbosityContextByCobraCmd`. |
| `--log-json` | `false` | Switch all logging to JSON lines on `stderr`. Can also be enabled by the environment variable `LOG_FORMAT=json`. |

- A flag is only added if the root command does not define a flag with this name already.
- `--log-json`:
    - Switches **all** logging of the process to JSON, see the JSON logging section of the [logging](../logging/logging.spec.md) specification for the format.
    - Is implemented by calling `logging.EnableJsonLogging()`. The format itself is implemented in the [logging](../logging/README.md) package and not in this package.
    - Is activated by a `cobra.OnInitialize` function. It runs after the flags are parsed and before the `Run` function of any command. This way no command has to handle the flag and no command can forget it. The flag can be placed anywhere on the command line (e.g. `<command> --log-json` and `--log-json <command>`).
    - Only **enables** the JSON logging. If the flag is not set the logging is not touched, so an application can enable the JSON logging on its own.
    - Is independent of `--verbose`. `--verbose` decides which messages are emitted, `--log-json` decides the format of the emitted messages.
    - Does not change `stdout`. The result of a command is written to `stdout` as before.
- Because `cobra.OnInitialize` is global, calling `AddDefaultCommands` for more than one root command in the same process registers one initializer per root command. This is harmless since the initializers only enable.

### Environment variable LOG_FORMAT

- The same `cobra.OnInitialize` function which handles `--log-json` also calls `logging.EnableJsonLoggingByEnvironment()`. The values and the rules are defined in the [logging](../logging/logging.spec.md) specification.
    - `LOG_FORMAT=json` enables the JSON logging for every command, without a flag. This is meant for containers where the command line is hard to change.
    - `LOG_FORMAT=text` or an unset or empty variable does not change anything.
- The environment variable is evaluated **before** the flag. Both only enable, so the JSON logging is active if either of them requests it:

    | `LOG_FORMAT` | `--log-json` | Result |
    |---|---|---|
    | unset, empty or `text` | not set | text |
    | unset, empty or `text` | set | JSON |
    | `json` | not set | JSON |
    | `json` | set | JSON |

- `--log-json=false` does not override `LOG_FORMAT=json`. Unset the variable to get the text logging.
- An unsupported value (e.g. `LOG_FORMAT=jsn`) is an error. As for all CLI input the command fails fast with `mustutils.Must0` before the `Run` function of the command is executed. A typo is therefore never ignored silently.
- Reading the variable and the validation are implemented in the `logging` package. This package only wires it.

## Testing

- Test the global flags with a root command, an additional probe command and `rootCmd.SetArgs`:
    - The flags are registered with the default `false`.
    - Without `--log-json` the JSON logging stays disabled.
    - With `--log-json` in front of and behind the subcommand the JSON logging is enabled while the command runs.
    - Always disable the JSON logging again and reset the flag at the end of the test.
- Test `LOG_FORMAT` with `t.Setenv`:
    - Clear `LOG_FORMAT` in the test helper so the tests do not depend on the environment of the developer or the CI.
    - `json` enables the JSON logging without the flag.
    - `text` keeps the text logging, and the flag still enables the JSON logging.
    - An unsupported value is not tested in this package since the command terminates the process. It is tested in the `logging` package.

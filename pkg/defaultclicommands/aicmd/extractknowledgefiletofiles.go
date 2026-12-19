package aicmd

import (
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/aiutils"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

func NewExtractKnowledgeFileToFilesCmd() *cobra.Command {
	const short = "Write the files of a knowledge file back to their paths."

	cmd := &cobra.Command{
		Use:   "extract-knowledge-file-to-files [knowledge-file]",
		Short: short,
		Long: short + `

This is the reverse operation of 'concat-files-to-knowledge-file'.

The knowledge is read from the given file. Without a file argument, or with '-', it is read from stdin.
Every file in the knowledge is written to the path stored in its block.
The paths are used exactly as stored: they are not resolved or rebased.
Missing parent directories are created and existing files are overwritten.
The whole input is validated before anything is written.
The paths of the written files are printed to stdout, one per line.

Paste the knowledge directly:
    Run the command without argument, paste the knowledge, press Enter and then Ctrl+D.
    Nothing is written before Ctrl+D ends the input.
    A terminal limits a single pasted line to about 4000 characters. Use the clipboard
    pipe or a file for knowledge with longer lines.

Usage:
    ` + os.Args[0] + ` ai extract-knowledge-file-to-files [knowledge-file]

Usage example:
    ` + os.Args[0] + ` ai extract-knowledge-file-to-files knowledge.txt
    ` + os.Args[0] + ` ai extract-knowledge-file-to-files            # paste, Enter, Ctrl+D
    wl-paste | ` + os.Args[0] + ` ai extract-knowledge-file-to-files
    ` + os.Args[0] + ` ai extract-knowledge-file-to-files <<'KNOWLEDGE_EOF'
    <paste>
    KNOWLEDGE_EOF`,
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			if len(args) > 1 {
				logging.LogFatal("Please specify at most one knowledge file. Without an argument stdin is used.")
			}

			var knowledge []byte
			if len(args) == 0 || args[0] == "-" {
				if stdinIsTerminal(cmd) {
					// Shown on stderr so stdout only contains the written paths.
					fmt.Fprintln(cmd.ErrOrStderr(), "Paste the knowledge file now, then press Enter and Ctrl+D. Nothing is written before Ctrl+D.")
				}

				knowledge = mustutils.Must(io.ReadAll(cmd.InOrStdin()))
			} else {
				knowledge = mustutils.Must(os.ReadFile(args[0]))
			}

			written := mustutils.Must(aiutils.ExtractKnowledgeFileToFiles(ctx, string(knowledge)))

			for _, path := range written {
				fmt.Fprintln(cmd.OutOrStdout(), path)
			}

			logging.LogGoodByCtxf(ctx, "Extracted '%d' files from the knowledge file.", len(written))
		},
	}

	return cmd
}

// Returns true if the command reads from an interactive terminal and not from a pipe, a file or a heredoc.
func stdinIsTerminal(cmd *cobra.Command) bool {
	if cmd.InOrStdin() != io.Reader(os.Stdin) {
		return false
	}

	info, err := os.Stdin.Stat()
	if err != nil {
		return false
	}

	return info.Mode()&os.ModeCharDevice != 0
}

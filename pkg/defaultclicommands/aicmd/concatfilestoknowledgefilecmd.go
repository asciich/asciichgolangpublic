package aicmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/aiutils"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

func NewConcatFilesToKnowledgeFileCmd() *cobra.Command {
	const short = "Concat files to one knowledge file."

	cmd := &cobra.Command{
		Use:   "concat-files-to-knowledge-file <path>...",
		Short: short,
		Long: short + `

Every path is either a file or a directory.
Directories are searched recursively for files.
The result is written to stdout, so it can be redirected to a file or piped to the clipboard.

The reverse operation is 'extract-knowledge-file-to-files'. It writes all files of a knowledge file back to the paths stored in it.

Usage:
    ` + os.Args[0] + ` ai concat-files-to-knowledge-file <path>...

Usage example:
    ` + os.Args[0] + ` ai concat-files-to-knowledge-file a.txt b.txt
    ` + os.Args[0] + ` ai concat-files-to-knowledge-file cmd pkg/aiutils > knowledge.txt

Restore the files again:
    ` + os.Args[0] + ` ai extract-knowledge-file-to-files knowledge.txt`,
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			if len(args) < 1 {
				logging.LogFatal("Please specify at least one file or directory to include.")
			}

			// The output already ends with a newline, so Print is used instead of Println.
			fmt.Print(mustutils.Must(aiutils.ConcatFilesToKnowledgeFile(ctx, args)))
		},
	}

	return cmd
}

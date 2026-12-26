package commandexecutorpdfutils

import (
	"context"
	"fmt"

	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/fileformats/pdfutils/genericpdfutils"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/parameteroptions"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// Concat merges the PDF files inputPaths in the given order into the PDF file outputPath using the commandExecutor.
//
// The implementation uses Ghostscript ('gs') which must be installed on the machine behind the commandExecutor.
// An already existing outputPath is overwritten.
// The outputPath must end with '.pdf' and must not be one of the input files.
//
// No root privileges are required.
func Concat(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, inputPaths []string, outputPath string) error {
	if commandExecutor == nil {
		return tracederrors.TracedErrorNil("commandExecutor")
	}

	err := genericpdfutils.CheckConcatParameters(inputPaths, outputPath)
	if err != nil {
		return err
	}

	logging.LogInfoByCtxf(ctx, "Concat of '%d' PDF files as '%s' using Ghostscript started.", len(inputPaths), outputPath)

	command := []string{
		"gs",
		"-dBATCH",
		"-dNOPAUSE",
		"-q",
		"-sDEVICE=pdfwrite",
		fmt.Sprintf("-sOutputFile=%s", outputPath),
	}
	command = append(command, inputPaths...)

	_, err = commandExecutor.RunCommand(
		ctx,
		&parameteroptions.RunCommandOptions{
			Command: command,
		},
	)
	if err != nil {
		return tracederrors.TracedErrorf("Concat of PDFs as '%s' using Ghostscript failed: %w", outputPath, err)
	}

	logging.LogChangedByCtxf(ctx, "Concatenated '%d' PDF files as '%s' using Ghostscript.", len(inputPaths), outputPath)
	logging.LogInfoByCtxf(ctx, "Concat of '%d' PDF files as '%s' using Ghostscript finished.", len(inputPaths), outputPath)

	return nil
}

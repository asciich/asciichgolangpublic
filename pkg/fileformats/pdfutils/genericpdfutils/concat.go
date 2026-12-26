package genericpdfutils

import (
	"path/filepath"
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// CheckConcatParameters validates the parameters used to concatenate PDF files.
//
// It is shared by all implementations so they behave the same for invalid input.
// The function operates purely on in-memory data and performs no IO.
func CheckConcatParameters(inputPaths []string, outputPath string) error {
	if len(inputPaths) == 0 {
		return tracederrors.TracedError("inputPaths has no elements")
	}

	if outputPath == "" {
		return tracederrors.TracedErrorEmptyString("outputPath")
	}

	if !strings.HasSuffix(outputPath, ".pdf") {
		return tracederrors.TracedErrorf("outputPath must end with '.pdf' but got '%s'", outputPath)
	}

	cleanedOutputPath := filepath.Clean(outputPath)

	for i, inputPath := range inputPaths {
		if inputPath == "" {
			return tracederrors.TracedErrorf("inputPaths[%d] is an empty string", i)
		}

		if filepath.Clean(inputPath) == cleanedOutputPath {
			return tracederrors.TracedErrorf("outputPath '%s' must not be one of the input files", outputPath)
		}
	}

	return nil
}

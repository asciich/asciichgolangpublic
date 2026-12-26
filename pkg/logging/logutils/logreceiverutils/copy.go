package logreceiverutils

import (
	"bufio"
	"context"
	"errors"
	"io"
	"sync"

	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// Copies all lines of all readers to the writer.
//
// The readers are read concurrently, but every line is written as a whole.
// This way lines of different readers (e.g. the TCP and the UDP receiver) are never mixed.
// A last line without trailing newline is written with a newline.
//
// Blocks until all readers are finished (io.EOF, e.g. after the context of the receivers is done).
// Returns the errors of the readers and the writer.
func CopyJsonLines(ctx context.Context, writer io.Writer, readers ...io.Reader) error {
	if writer == nil {
		return tracederrors.TracedErrorNil("writer")
	}

	if len(readers) == 0 {
		return tracederrors.TracedErrorf("No readers given.")
	}

	logging.LogInfoByCtxf(ctx, "Copy json lines of '%d' readers started.", len(readers))

	var writeMutex sync.Mutex
	var waitGroup sync.WaitGroup
	errs := make([]error, len(readers))

	for i, reader := range readers {
		waitGroup.Add(1)
		go func() {
			defer waitGroup.Done()
			errs[i] = copyLines(reader, writer, &writeMutex)
		}()
	}

	waitGroup.Wait()

	err := errors.Join(errs...)
	if err != nil {
		return err
	}

	logging.LogInfoByCtxf(ctx, "Copy json lines of '%d' readers finished.", len(readers))

	return nil
}

func copyLines(reader io.Reader, writer io.Writer, writeMutex *sync.Mutex) error {
	if reader == nil {
		return tracederrors.TracedErrorNil("reader")
	}

	bufferedReader := bufio.NewReader(reader)
	for {
		line, readErr := bufferedReader.ReadBytes('\n')

		if len(line) > 0 {
			if line[len(line)-1] != '\n' {
				line = append(line, '\n')
			}

			writeMutex.Lock()
			_, writeErr := writer.Write(line)
			writeMutex.Unlock()

			if writeErr != nil {
				return tracederrors.TracedErrorf("Write line failed: %w", writeErr)
			}
		}

		if readErr != nil {
			if errors.Is(readErr, io.EOF) {
				return nil
			}

			return tracederrors.TracedErrorf("Read line failed: %w", readErr)
		}
	}
}

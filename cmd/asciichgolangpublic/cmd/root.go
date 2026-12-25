package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/cobrautils"
	"github.com/asciich/asciichgolangpublic/pkg/defaultclicommands"
	"github.com/asciich/asciichgolangpublic/pkg/opentelemetryutils"
)

func NewRootCmd() (*cobra.Command, error) {
	cmd := &cobra.Command{
		Use:   "asciichgolangpublic",
		Short: "System admin helper",
	}

	err := defaultclicommands.AddDefaultCommands(cmd)
	if err != nil {
		return nil, err
	}

	return cmd, nil
}

func Execute() {
	rootCmd, err := NewRootCmd()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// OpenTelemetry is always enabled. Every run is one trace and
	// the JSON logging writes the trace ID with every message.
	ctx, err := opentelemetryutils.Start(
		context.Background(),
		rootCmd.Name(),
		cobrautils.GetCommandPath(rootCmd, os.Args[1:]),
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	runErr := rootCmd.ExecuteContext(ctx)

	finishErr := opentelemetryutils.Finish(runErr)
	if finishErr != nil {
		// Failing to flush the telemetry must not change the result of the command.
		fmt.Fprintln(os.Stderr, "Warning: "+finishErr.Error())
	}

	if runErr != nil {
		fmt.Fprintln(os.Stderr, runErr)
		os.Exit(1)
	}
}

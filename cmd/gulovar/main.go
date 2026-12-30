// Copyright Gulovar 2026
// SPDX-License-Identifier: GPL-3.0-only

// Command gulovar talks to the Gulovar inference gateway.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime/debug"
	"strings"

	"github.com/spf13/cobra"
)

var version string

func buildVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := run(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

type usageError struct{ error }

func usage(format string, args ...any) error {
	return usageError{fmt.Errorf(format, args...)}
}

func run(ctx context.Context, args []string, in io.Reader, out, stderr io.Writer) int {
	root := newRoot()
	root.SetArgs(args)
	root.SetIn(in)
	root.SetOut(out)
	root.SetErr(stderr)

	// Cobra validates flags and arguments before running the pre-run hook.
	code := 2
	root.PersistentPreRun = func(*cobra.Command, []string) { code = 1 }
	err := root.ExecuteContext(ctx)
	if ctx.Err() != nil {
		return 130
	}
	if err == nil {
		return 0
	}

	if _, ok := errors.AsType[usageError](err); ok {
		code = 2
	}
	message := err.Error()
	if strings.HasPrefix(message, "unknown command ") {
		message = "Unknown" + message[len("unknown"):]
	}
	_, _ = fmt.Fprintln(stderr, "Error:", message)
	return code
}

func newRoot() *cobra.Command {
	root := &cobra.Command{
		Use:   "gulovar",
		Short: "Private access to open-weight models",
		Long: `Private access to open-weight models.

Default server: ` + defaultBaseURL + `
Set GULOVAR_BASE_URL to use another server.
Chat uses GULOVAR_API_KEY when set, otherwise your saved sign-in.`,
		Example:       "  gulovar models\n  gulovar auth login\n  gulovar chat -m qwen3-32b 'Explain DNS'",
		Version:       buildVersion(),
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.AddCommand(authCommand(), keyCommand(), walletCommand(), modelsCommand(), chatCommand())
	root.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "Print the Gulovar CLI version",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, err := fmt.Fprintln(cmd.OutOrStdout(), "gulovar version", root.Version)
			return err
		},
	})
	return root
}

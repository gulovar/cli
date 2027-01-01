// Copyright Gulovar 2026, 2027
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/term"
)

func authCommand() *cobra.Command {
	auth := &cobra.Command{
		Use: "auth", GroupID: "access",
		Short: "Sign in, sign out, or check your session", Args: cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error { return usage("use gulovar auth login, logout, or status") },
	}
	auth.AddCommand(&cobra.Command{
		Use: "login", Short: "Sign in for one hour", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			g, err := server()
			if err != nil {
				return err
			}
			cmd.PrintErrln("Sign in to", g)
			return login(cmd, g, hiddenInput(cmd))
		},
	}, &cobra.Command{
		Use: "logout", Short: "Remove the saved key from this computer", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := forget(); err != nil {
				return err
			}
			cmd.PrintErrln("Signed out on this computer.")
			return nil
		},
	}, &cobra.Command{
		Use: "status", Short: "Show the saved server and expiry", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			g, err := server()
			if err != nil {
				return err
			}
			_, until, err := g.credentials()
			if err != nil {
				return err
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Signed in to %s until %s.\n", g, until.Format(time.RFC3339))
			return err
		},
	})
	return auth
}

func keyCommand() *cobra.Command {
	return &cobra.Command{
		Use: "api-key", GroupID: "access",
		Short: "Print the saved API key for another program", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			g, err := server()
			if err != nil {
				return err
			}
			key, until, err := g.credentials()
			if err != nil {
				return err
			}
			if terminal(cmd.OutOrStdout()) {
				cmd.PrintErrln("Anyone with this key can spend your credit until", until.Format(time.RFC3339))
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), key)
			return err
		},
	}
}

func terminal(stream any) bool {
	f, ok := stream.(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}

type prompt func(string) (string, error)

func hiddenInput(cmd *cobra.Command) prompt {
	return func(label string) (string, error) {
		if !terminal(cmd.InOrStdin()) {
			return "", usage("signing in needs a terminal")
		}
		fd := int(cmd.InOrStdin().(*os.File).Fd())
		state, err := term.GetState(fd)
		if err != nil {
			return "", err
		}
		cmd.PrintErr(label, ": ")
		defer cmd.PrintErrln()
		// ReadPassword can stay blocked on a read after Ctrl-C.
		type answer struct {
			value []byte
			err   error
		}
		done := make(chan answer, 1)
		go func() {
			value, err := term.ReadPassword(fd)
			done <- answer{value, err}
		}()
		select {
		case <-cmd.Context().Done():
			_ = term.Restore(fd, state)
			return "", cmd.Context().Err()
		case a := <-done:
			return strings.TrimSpace(string(a.value)), a.err
		}
	}
}

var (
	accessPattern = regexp.MustCompile(`(?i)^([A-Z2-9]{4}[- ]?){5}[A-Z2-9]{4}$`)
	otpPattern    = regexp.MustCompile(`^[0-9]{6}$`)
)

type factors struct {
	Code string `json:"code"`
	OTP  string `json:"otp"`
}

func askFactors(ask prompt, code string) (factors, error) {
	if code == "" {
		var err error
		code, err = ask("Access code")
		if err != nil {
			return factors{}, err
		}
	}
	if !accessPattern.MatchString(code) {
		return factors{}, usage("the access code has six groups of four characters")
	}
	otp, err := ask("Authenticator code")
	if err != nil {
		return factors{}, err
	}
	if !otpPattern.MatchString(otp) {
		return factors{}, usage("the authenticator code has six digits")
	}
	return factors{code, otp}, nil
}

func login(cmd *cobra.Command, g gateway, ask prompt) error {
	input, err := askFactors(ask, "")
	if err != nil {
		return err
	}
	var reply struct {
		Key     string `json:"access_token"`
		Seconds int    `json:"expires_in"`
	}
	start := time.Now()
	if err = g.call(cmd.Context(), "/v1/wallet/keys/create", "", input, &reply); err != nil {
		return err
	}
	if !keyPattern.MatchString(reply.Key) || reply.Seconds < 1 || reply.Seconds > 3600 {
		return errInvalidResponse
	}
	until := start.Add(time.Duration(reply.Seconds) * time.Second)
	if err = saveSession(g, reply.Key, until); err != nil {
		return fmt.Errorf("save sign-in: %w", err)
	}
	cmd.PrintErrln("Signed in until", until.Format(time.RFC3339))
	return nil
}

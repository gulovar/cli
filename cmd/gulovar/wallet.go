// Copyright Gulovar 2026, 2027
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/spf13/cobra"
)

func walletCommand() *cobra.Command {
	wallet := &cobra.Command{
		Use: "wallet", GroupID: "access",
		Short: "Create or permanently delete a wallet",
		Args:  cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	wallet.AddCommand(walletAction("create", "Set up a wallet with an authenticator app", createWallet),
		walletAction("delete", "Permanently delete a wallet, its balance and its API keys", deleteWallet))
	return wallet
}

func walletAction(name, description string, action func(*cobra.Command, gateway, prompt) error) *cobra.Command {
	return &cobra.Command{
		Use: name, Short: description, Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !terminal(cmd.InOrStdin()) || !terminal(cmd.ErrOrStderr()) {
				return usage("wallet %s needs a terminal for input and prompts", name)
			}
			g, err := server()
			if err != nil {
				return err
			}
			cmd.PrintErrln("Wallet server:", g)
			return action(cmd, g, hiddenInput(cmd))
		},
	}
}

type walletSession struct {
	Token string `json:"token"`
}

var (
	setupPattern  = regexp.MustCompile(`^[A-Z2-7]{32}$`)
	walletPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{43}$`)
)

func createWallet(cmd *cobra.Command, g gateway, ask prompt) error {
	var setup struct{ Code, Secret string }
	if err := g.call(cmd.Context(), "/v1/wallet/create", "", struct{}{}, &setup); err != nil {
		return err
	}
	if !accessPattern.MatchString(setup.Code) || !setupPattern.MatchString(setup.Secret) {
		return errInvalidResponse
	}
	cmd.PrintErrln("Save these separately. Losing either can permanently lock you out.")
	cmd.PrintErrln("Access code:", setup.Code)
	cmd.PrintErrln("Authenticator setup key:", setup.Secret)
	cmd.PrintErrln("Add the setup key to your authenticator app. You have 15 minutes.")
	input, err := askFactors(ask, setup.Code)
	if err != nil {
		return err
	}
	var session walletSession
	if err = g.call(cmd.Context(), "/v1/wallet/activate", "", input, &session); err != nil {
		return err
	}
	cmd.PrintErrln("Wallet created. Wait for a new code, then run gulovar auth login to check your backup.")
	return session.lock(cmd.Context(), g)
}

// A wallet session is separate from the key used for inference. Never save it.
func (s walletSession) lock(ctx context.Context, g gateway) error {
	if !walletPattern.MatchString(s.Token) {
		return errInvalidResponse
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	var reply struct{ Locked bool }
	err := g.call(ctx, "/v1/wallet/sessions/end", s.Token, struct{}{}, &reply)
	if err != nil {
		return fmt.Errorf("lock wallet: %w", err)
	}
	if !reply.Locked {
		return errInvalidResponse
	}
	return nil
}

func deleteWallet(cmd *cobra.Command, g gateway, ask prompt) (err error) {
	cmd.PrintErrln("This permanently deletes the wallet, all remaining credit and all API keys.")
	cmd.PrintErrln("Enter the codes for the wallet you want to delete. Input stays hidden.")
	input, err := askFactors(ask, "")
	if err != nil {
		return err
	}
	var session walletSession
	if err = g.call(cmd.Context(), "/v1/wallet/sessions/create", "", input, &session); err != nil {
		return err
	}
	if !walletPattern.MatchString(session.Token) {
		return errInvalidResponse
	}
	var deleted bool
	defer func() {
		if !deleted {
			err = errors.Join(err, session.lock(cmd.Context(), g))
		}
	}()
	suffix := input.Code[len(input.Code)-4:]
	confirm, err := ask("Type DELETE to permanently delete the wallet ending in " + suffix)
	if err != nil {
		return err
	}
	if confirm != "DELETE" {
		return errors.New("cancelled. Wallet kept")
	}
	var reply struct{ Deleted bool }
	if err = g.call(cmd.Context(), "/v1/wallet/delete", session.Token, struct{}{}, &reply); err != nil {
		return err
	}
	if !reply.Deleted {
		return errInvalidResponse
	}
	deleted = true
	cmd.PrintErrln("Wallet deleted. All its API keys have ended.")
	// The gateway doesn't identify which wallet owns a saved API key.
	if _, _, err := g.credentials(); err == nil {
		cmd.PrintErrln("If you signed in with this wallet, run gulovar auth logout to remove the saved key.")
	}
	return nil
}

// Copyright Gulovar 2026
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"

	"github.com/spf13/cobra"
)

const chatPath = "/v1/chat/completions"

type chatOptions struct {
	model          string
	tokens         int
	dryRun, asJSON bool
}

func chatCommand() *cobra.Command {
	var opts chatOptions
	cmd := &cobra.Command{
		Use: "chat -m MODEL [message...]", GroupID: "inference",
		Short:   "Send a prompt to a model",
		Long:    "Send a prompt from the command line or standard input.",
		Example: "gulovar chat -m qwen3-32b 'Explain DNS'\ngulovar chat -m Qwen/Qwen3-32B -n 512 < question.txt",
		RunE:    opts.run,
	}
	cmd.Flags().SortFlags = false
	cmd.Flags().StringVarP(&opts.model, "model", "m", "", "Full model ID or short name")
	cmd.Flags().IntVarP(&opts.tokens, "max-tokens", "n", 256, "Maximum reply length in tokens, 1 to 8192")
	cmd.Flags().BoolVar(&opts.dryRun, "dry-run", false, "Preview request JSON (short names need a lookup)")
	cmd.Flags().BoolVar(&opts.asJSON, "json", false, "Print the full response as JSON")
	return cmd
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model     string    `json:"model"`
	Messages  []message `json:"messages"`
	MaxTokens int       `json:"max_tokens"`
}

func (o *chatOptions) run(cmd *cobra.Command, args []string) error {
	if strings.TrimSpace(o.model) == "" {
		return usage("Choose a model with -m. Run gulovar models")
	}
	if o.tokens < 1 || o.tokens > 8192 {
		return usage("--max-tokens must be from 1 to 8192")
	}
	text := strings.Join(args, " ")
	if len(args) == 0 && !terminal(cmd.InOrStdin()) {
		data, err := io.ReadAll(io.LimitReader(cmd.InOrStdin(), maxRequest+1))
		if err != nil {
			return err
		}
		if len(data) > maxRequest {
			return usage("request exceeds 256 KiB")
		}
		text = string(data)
	}
	if strings.TrimSpace(text) == "" {
		return usage("the message is empty. Pass a question or pipe it to chat")
	}
	id, err := resolve(cmd, o.model)
	if err != nil {
		return err
	}
	request := chatRequest{id, []message{{"user", text}}, o.tokens}
	data, err := json.Marshal(request)
	if err != nil {
		return err
	}
	if len(data) > maxRequest {
		return usage("request exceeds 256 KiB")
	}
	out := cmd.OutOrStdout()
	if o.dryRun {
		_, err = fmt.Fprintln(out, string(data))
		return err
	}
	g, err := server()
	if err != nil {
		return err
	}
	key := os.Getenv("GULOVAR_API_KEY")
	if key == "" {
		key, _, err = g.credentials()
		if err != nil {
			return err
		}
	}
	var raw json.RawMessage
	if err = g.call(cmd.Context(), chatPath, key, json.RawMessage(data), &raw); err != nil {
		return err
	}
	if o.asJSON {
		return json.NewEncoder(out).Encode(raw)
	}
	var reply struct {
		Choices []struct {
			Message struct{ Content *string }
			Finish  string `json:"finish_reason"`
		}
	}
	if json.Unmarshal(raw, &reply) != nil || len(reply.Choices) == 0 || reply.Choices[0].Message.Content == nil {
		return errors.New("the model sent no text. Use --json to see the full reply")
	}
	answer := *reply.Choices[0].Message.Content
	if terminal(out) {
		answer = printable(answer)
		if reply.Choices[0].Finish == "length" {
			cmd.PrintErrln("Reply reached the token limit. Use -n to allow more.")
		}
	}
	_, err = fmt.Fprintln(out, answer)
	return err
}

// Keep control sequences from model output out of an interactive terminal.
func printable(text string) string {
	return strings.Map(func(r rune) rune {
		if r != '\n' && r != '\t' && unicode.IsControl(r) {
			return -1
		}
		return r
	}, text)
}

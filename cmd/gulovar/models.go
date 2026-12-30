// Copyright Gulovar 2026
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"text/tabwriter"
	"unicode"

	"github.com/spf13/cobra"
)

type model struct {
	ID string `json:"id"`
}

var suffixPattern = regexp.MustCompile(`(-bf16)?-abliterated.*$`)

func (m model) alias() string {
	name := strings.ToLower(m.ID[strings.LastIndex(m.ID, "/")+1:])
	name = strings.TrimPrefix(strings.TrimPrefix(name, "huihui-"), "rbinrs-")
	return suffixPattern.ReplaceAllString(name, "")
}

func (g gateway) models(ctx context.Context) ([]model, json.RawMessage, error) {
	var raw json.RawMessage
	if err := g.call(ctx, "/v1/models", "", nil, &raw); err != nil {
		return nil, nil, err
	}
	var list struct{ Data []model }
	if json.Unmarshal(raw, &list) != nil || list.Data == nil {
		return nil, nil, errInvalidResponse
	}
	for _, m := range list.Data {
		if m.alias() == "" || strings.IndexFunc(m.ID, func(r rune) bool { return !unicode.IsPrint(r) || unicode.IsSpace(r) }) >= 0 {
			return nil, nil, errInvalidResponse
		}
	}
	return list.Data, raw, nil
}

func modelsCommand() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use: "models", GroupID: "inference",
		Short: "List models and their short names", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			g, err := server()
			if err != nil {
				return err
			}
			models, raw, err := g.models(cmd.Context())
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			if asJSON {
				return json.NewEncoder(out).Encode(raw)
			}
			table := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
			interactive := terminal(out)
			for _, m := range models {
				if interactive {
					_, err = fmt.Fprintf(table, "%s\t%s\n", m.alias(), m.ID)
				} else {
					_, err = fmt.Fprintln(out, m.ID)
				}
				if err != nil {
					return err
				}
			}
			return table.Flush()
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print the full model catalogue as JSON")
	return cmd
}

func resolve(cmd *cobra.Command, name string) (string, error) {
	if strings.Contains(name, "/") {
		return name, nil
	}
	g, err := server()
	if err != nil {
		return "", err
	}
	models, _, err := g.models(cmd.Context())
	if err != nil {
		return "", err
	}
	wanted := strings.TrimSuffix(strings.ToLower(name), ":original")
	var exact, partial []string
	for _, m := range models {
		alias := m.alias()
		if alias == wanted {
			exact = append(exact, m.ID)
		} else if strings.HasPrefix(alias, wanted) {
			partial = append(partial, m.ID)
		}
	}
	if len(exact) == 1 {
		return exact[0], nil
	}
	if len(exact) > 0 {
		partial = exact
	}
	switch len(partial) {
	case 0:
		return "", usage("no model called %q. Run gulovar models", name)
	case 1:
		cmd.PrintErrln("Using", partial[0])
		return partial[0], nil
	default:
		for i, id := range partial {
			partial[i] = model{id}.alias() + "  " + id
		}
		return "", usage("%q matches more than one model. Choose a full ID:\n  %s", name, strings.Join(partial, "\n  "))
	}
}

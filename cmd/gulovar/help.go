// Copyright Gulovar 2026
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"golang.org/x/term"
)

type helpPage struct {
	out   io.Writer
	width int
	color bool
}

func showHelp(cmd *cobra.Command, _ []string) {
	h := helpPage{out: cmd.OutOrStdout(), width: 80}
	if f, ok := h.out.(*os.File); ok && terminal(f) {
		if width, _, err := term.GetSize(int(f.Fd())); err == nil && width > 0 {
			h.width = width
		}
		if os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb" {
			if restore := enableColor(f); restore != nil {
				defer restore()
				h.color = true
			}
		}
	}
	h.render(cmd)
}

func (h helpPage) style(code, text string) string {
	if !h.color {
		return text
	}
	return "\x1b[" + code + "m" + text + "\x1b[0m"
}

func (h helpPage) line(text string) {
	_, _ = fmt.Fprintln(h.out, text)
}

func (h helpPage) section(title string) {
	h.line("\n" + h.style("1;32", title))
}

// Measure plain labels so color never changes the column alignment.
func (h helpPage) row(label, description string, column int) {
	prefix := "  " + h.style("36", label)
	if h.width-column < 32 || len(label)+4 > column {
		h.line(prefix)
		column = 4
		prefix = "    "
	} else {
		prefix += strings.Repeat(" ", column-2-len(label))
	}
	// Wrap descriptions under their first word, keeping long tokens intact.
	for space := h.width - column; space > 0 && len(description) > space; {
		i := strings.LastIndexByte(description[:space+1], ' ')
		if i < 0 {
			break
		}
		h.line(prefix + description[:i])
		prefix = strings.Repeat(" ", column)
		description = description[i+1:]
	}
	h.line(prefix + description)
}

func (h helpPage) render(cmd *cobra.Command) {
	path, usage := cmd.CommandPath(), cmd.UseLine()
	if cmd.HasAvailableSubCommands() {
		usage = path + " <command> [flags]"
	}
	title := h.style("1;32", path)
	if cmd.Long != "" {
		h.line(title)
		h.line(strings.TrimSpace(cmd.Long))
	} else if len(path)+len(cmd.Short)+5 > h.width {
		h.line(title)
		h.line(cmd.Short)
	} else {
		h.line(title + "  ·  " + cmd.Short)
	}
	h.line("\n" + h.style("1;32", "Usage:") + "  " + h.style("1", usage))

	for _, group := range cmd.Groups() {
		h.commands(cmd, group.ID, group.Title)
	}
	h.commands(cmd, "", "Commands")

	if cmd.HasAvailableFlags() {
		h.section("Flags")
		h.flags(cmd.Flags())
	}
	if cmd.HasExample() {
		h.section("Examples")
		for example := range strings.SplitSeq(cmd.Example, "\n") {
			h.line("  " + h.style("1", example))
		}
	}
	if !cmd.HasParent() {
		h.section("Environment")
		h.row("GULOVAR_BASE_URL", "API endpoint (default "+defaultBaseURL+")", 21)
		h.row("GULOVAR_API_KEY", "Override the saved key for chat", 21)
	}
	if cmd.HasAvailableSubCommands() {
		h.line("\nRun " + h.style("36", path+" <command> -h") + " for command help.")
	}
}

func (h helpPage) commands(cmd *cobra.Command, group, title string) {
	for _, sub := range cmd.Commands() {
		if sub.GroupID != group || (!sub.IsAvailableCommand() && sub.Name() != "help") {
			continue
		}
		if title != "" {
			h.section(title)
			title = ""
		}
		description := sub.Short
		switch sub.Name() {
		case "completion":
			description = "Generate shell completions"
		case "help":
			description = "Show help for a command"
		}
		h.row(sub.Name(), description, 18)
	}
}

func (h helpPage) flags(flags *pflag.FlagSet) {
	column := 18
	var rows [][2]string
	flags.VisitAll(func(f *pflag.Flag) {
		if f.Hidden {
			return
		}
		label, description := flagHelp(f)
		column = max(column, len(label)+4)
		rows = append(rows, [2]string{label, description})
	})
	for _, row := range rows {
		h.row(row[0], row[1], column)
	}
}

func flagHelp(f *pflag.Flag) (string, string) {
	label, description := "    --"+f.Name, f.Usage
	if f.Shorthand != "" {
		label = "-" + f.Shorthand + ", --" + f.Name
	}
	switch f.Name {
	case "help":
		description = "Show this help"
	case "version":
		description = "Print the CLI version"
	case "model":
		label += " MODEL"
	case "max-tokens":
		label += " N"
		description += " (default " + f.DefValue + ")"
	}
	return label, description
}

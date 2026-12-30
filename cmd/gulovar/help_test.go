// Copyright Gulovar 2026
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"bytes"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCommandHelp(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		want []string
	}{
		{"auth", []string{"gulovar auth <command>", "login", "logout", "status"}},
		{"auth login", []string{"gulovar auth login [flags]", "one hour"}},
		{"wallet", []string{"create", "delete"}},
		{"chat", []string{"--model MODEL", "--max-tokens N", "default 256", "--dry-run", "--json", "< question.txt"}},
		{"models", []string{"--json"}},
		{"completion bash", []string{"source <(gulovar completion bash)", "--no-descriptions"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := strings.Fields(tc.name)
			out, stderr := execute(t, 0, "", append(args, "-h")...)
			assert.Empty(t, stderr)
			long, _ := execute(t, 0, "", append(args, "--help")...)
			topic, _ := execute(t, 0, "", append([]string{"help"}, args...)...)
			assert.True(t, strings.HasPrefix(out, "gulovar "+tc.name+"\n"))
			assert.Equal(t, out, long)
			assert.Equal(t, out, topic)
			assert.NotContains(t, out, "\x1b")
			assert.NotContains(t, out, "Environment")
			assert.Contains(t, out, "-h, --help")
			for _, text := range tc.want {
				assert.Contains(t, out, text)
			}
		})
	}
}

func TestHelpLayout(t *testing.T) {
	t.Parallel()
	plain, _ := execute(t, 0, "", "-h")
	assert.NotContains(t, plain, "\x1b")
	assert.NotContains(t, plain, "__complete")
	assert.True(t, strings.HasPrefix(plain, "Gulovar CLI\n\nUsage:"))
	assert.True(t, strings.HasSuffix(plain, "Print the CLI version\n"))
	assert.NotContains(t, plain, "Examples")
	assert.NotContains(t, plain, "Environment")
	assert.NotContains(t, plain, "for command help.")
	rest := plain
	for _, text := range []string{"Usage:", "Models and chat", "  chat ", "  models ",
		"Wallet and access", "  api-key ", "  auth ", "  wallet ", "Tools", "  completion ",
		"  help ", "  version ", "Flags", "-h, --help", "-v, --version"} {
		var ok bool
		_, rest, ok = strings.Cut(rest, text)
		require.True(t, ok, "missing or out of order: %s", text)
	}

	root := newRoot()
	root.InitDefaultHelpCmd()
	root.InitDefaultCompletionCmd()
	root.InitDefaultHelpFlag()
	root.InitDefaultVersionFlag()
	var out bytes.Buffer
	helpPage{out: &out, width: 80, color: true}.render(root)
	assert.Contains(t, out.String(), "\x1b[")
	ansi := regexp.MustCompile("\x1b\\[[0-9;]+m")
	assert.Equal(t, plain, ansi.ReplaceAllString(out.String(), ""))

	out.Reset()
	helpPage{out: &out, width: 44}.render(root)
	assert.Contains(t, out.String(), "  chat\n    Send a prompt")
	for line := range strings.SplitSeq(out.String(), "\n") {
		assert.LessOrEqual(t, len(line), 44, line)
	}
}

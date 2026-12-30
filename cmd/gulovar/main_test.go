// Copyright Gulovar 2026
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func execute(t *testing.T, want int, input string, args ...string) (string, string) {
	t.Helper()
	var out, stderr bytes.Buffer
	code := run(t.Context(), args, strings.NewReader(input), &out, &stderr)
	require.Equal(t, want, code, stderr.String())
	if code != 0 {
		assert.Empty(t, out.String())
	}
	return out.String(), stderr.String()
}

func TestHelp(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{{}, {"help"}, {"--help"}, {"-h"}} {
		t.Run("gulovar "+strings.Join(args, " "), func(t *testing.T) {
			out, stderr := execute(t, 0, "", args...)
			assert.Contains(t, out, "Usage:")
			assert.Contains(t, out, "version")
			assert.Empty(t, stderr)
		})
	}
}

func TestVersion(t *testing.T) {
	t.Parallel()
	out, _ := execute(t, 0, "", "version")
	flag, _ := execute(t, 0, "", "--version")
	assert.Equal(t, out, flag)
	assert.NotEmpty(t, strings.TrimSpace(strings.TrimPrefix(out, "gulovar version ")))
}

func TestInvalidCommand(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{{"unknown"}, {"version", "extra"}, {"--bad"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			_, stderr := execute(t, 2, "", args...)
			assert.Contains(t, stderr, "Error:")
			assert.NotContains(t, stderr, "Usage:")
		})
	}
}

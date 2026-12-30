// Copyright Gulovar 2026
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestModels(t *testing.T) {
	const catalogue = `{"object":"list","data":[{"id":"Qwen/Qwen3-32B"},{"id":"Qwen/Qwen3-8B"},{"id":"Org/Mini"},{"id":"Org/Mini-Pro"}]}`
	serve(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/v1/models", r.URL.Path)
		assert.Empty(t, r.Header.Get("Authorization"))
		_, _ = io.WriteString(w, catalogue)
	})
	t.Setenv("GULOVAR_API_KEY", sampleKey)
	ids, _ := execute(t, 0, "", "models")
	assert.Equal(t, "Qwen/Qwen3-32B\nQwen/Qwen3-8B\nOrg/Mini\nOrg/Mini-Pro\n", ids)
	raw, _ := execute(t, 0, "", "models", "--json")
	assert.JSONEq(t, catalogue, raw)
	for _, tc := range []struct{ name, want string }{
		{"qwen3-32b", "Qwen/Qwen3-32B"}, {"MINI", "Org/Mini"}, {"mini-p", "Org/Mini-Pro"}, {"qwen3", ""}, {"unknown", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := []string{"chat", "-m", tc.name, "--dry-run", "question"}
			if tc.want == "" {
				_, stderr := execute(t, 2, "", args...)
				assert.Contains(t, stderr, tc.name)
				return
			}
			out, _ := execute(t, 0, "", args...)
			assert.Contains(t, out, tc.want)
		})
	}
}

func TestOfflineChat(t *testing.T) {
	isolate(t)
	out, _ := execute(t, 0, "", "chat", "-m", "org/model", "--dry-run", "hello", "there")
	assert.JSONEq(t, `{"model":"org/model","messages":[{"role":"user","content":"hello there"}],"max_tokens":256}`, out)
	for _, tc := range []struct{ name, input, limit string }{
		{"blank", " ", "1"}, {"zero", "ok", "0"}, {"too many tokens", "ok", "8193"}, {"oversized", strings.Repeat("x", maxRequest+1), "1"}, {"encoded size", strings.Repeat("\n", maxRequest/2), "1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			execute(t, 2, tc.input, "chat", "-m", "org/model", "--dry-run", "-n", tc.limit)
		})
	}
}

func TestChat(t *testing.T) {
	const reply = `{"choices":[{"message":{"content":"hi"}}],"usage":{"total_tokens":12}}`
	for _, source := range []string{"saved", "environment"} {
		t.Run(source, func(t *testing.T) {
			key := sampleKey
			if source == "environment" {
				key = "override"
			}
			g := serve(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, chatPath, r.URL.Path)
				assert.Equal(t, "Bearer "+key, r.Header.Get("Authorization"))
				var got chatRequest
				assert.NoError(t, json.NewDecoder(r.Body).Decode(&got))
				assert.Equal(t, chatRequest{"org/id", []message{{"user", "piped\n"}}, 8192}, got)
				_, _ = io.WriteString(w, reply)
			})
			require.NoError(t, saveSession(g, sampleKey, time.Now().Add(time.Hour)))
			if source == "environment" {
				t.Setenv("GULOVAR_API_KEY", key)
			}
			args := []string{"chat", "-m", "org/id", "-n", "8192"}
			text, _ := execute(t, 0, "piped\n", args...)
			assert.Equal(t, "hi\n", text)
			raw, _ := execute(t, 0, "piped\n", append(args, "--json")...)
			assert.JSONEq(t, reply, raw)
		})
	}
}

func TestChatError(t *testing.T) {
	serve(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "private data", http.StatusPaymentRequired)
	})
	t.Setenv("GULOVAR_API_KEY", sampleKey)
	_, stderr := execute(t, 1, "hello", "chat", "-m", "org/id")
	assert.Contains(t, stderr, "402")
	assert.NotContains(t, stderr, "private data")
	assert.NotContains(t, stderr, sampleKey)
}

func TestPrintable(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "hello\n\tworld", printable("\x1bhello\n\tworld\u009b\r"))
}

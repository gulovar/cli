// Copyright Gulovar 2026, 2027
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWallet(t *testing.T) {
	for _, tc := range []struct {
		name    string
		answers []string
		paths   []string
		failure string
	}{
		{"create", []string{"123456"}, []string{"create", "activate", "sessions/end"}, ""},
		{"cancel", []string{sampleCode, "123456", "no"}, []string{"sessions/create", "sessions/end"}, "cancelled"},
		{"delete", []string{sampleCode, "123456", "DELETE"}, []string{"sessions/create", "delete"}, ""},
		{"busy", []string{sampleCode, "123456", "DELETE"}, []string{"sessions/create", "delete", "sessions/end"}, "409"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			token := strings.Repeat("x", 43)
			var paths []string
			g := serve(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
				path := strings.TrimPrefix(r.URL.Path, "/v1/wallet/")
				paths = append(paths, path)
				if path == "sessions/end" || path == "delete" {
					assert.Equal(t, "Bearer "+token, r.Header.Get("Authorization"))
				} else {
					assert.Empty(t, r.Header.Get("Authorization"))
				}
				enc := json.NewEncoder(w)
				switch path {
				case "create":
					_ = enc.Encode(map[string]string{"code": sampleCode, "secret": strings.Repeat("A", 32)})
				case "activate", "sessions/create":
					var got factors
					assert.NoError(t, json.NewDecoder(r.Body).Decode(&got))
					assert.Equal(t, factors{sampleCode, "123456"}, got)
					_ = enc.Encode(walletSession{token})
				case "delete":
					if tc.name == "busy" {
						w.WriteHeader(http.StatusConflict)
						return
					}
					_ = enc.Encode(map[string]bool{"deleted": true})
				case "sessions/end":
					_ = enc.Encode(map[string]bool{"locked": true})
				default:
					t.Errorf("unexpected path %s", path)
				}
			})
			cmd, out := command(t)
			action := deleteWallet
			if tc.name == "create" {
				action = createWallet
			}
			err := action(cmd, g, prompts(t, tc.answers...))
			if tc.failure != "" {
				require.ErrorContains(t, err, tc.failure)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, tc.paths, paths)
			assert.NotContains(t, out.String(), token)
			if tc.name == "create" {
				assert.Contains(t, out.String(), sampleCode)
			}
			s, err := loadSession()
			require.NoError(t, err)
			assert.Empty(t, s)
		})
	}
}

func TestWalletNeedsTerminal(t *testing.T) {
	for _, action := range []string{"create", "delete"} {
		t.Run(action, func(t *testing.T) {
			_, stderr := execute(t, 2, "DELETE\n", "wallet", action)
			assert.Contains(t, stderr, "needs a terminal")
		})
	}
}

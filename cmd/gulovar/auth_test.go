// Copyright Gulovar 2026
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const sampleCode = "BCDE-FGHJ-KLMN-PQRS-TUVW-XYZ2"

var sampleKey = "gv1_" + strings.Repeat("a", 43)

func isolate(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("GULOVAR_BASE_URL", "")
	t.Setenv("GULOVAR_API_KEY", "")
	return filepath.Join(home, ".gulovar")
}

func serve(t *testing.T, handler http.HandlerFunc) gateway {
	t.Helper()
	isolate(t)
	s := httptest.NewServer(handler)
	t.Cleanup(s.Close)
	t.Setenv("GULOVAR_BASE_URL", s.URL+"/v1/")
	return gateway(s.URL)
}

func prompts(t *testing.T, answers ...string) prompt {
	t.Helper()
	return func(label string) (string, error) {
		require.NotEmpty(t, answers, label)
		value := answers[0]
		answers = answers[1:]
		return value, nil
	}
}

func command(t *testing.T) (*cobra.Command, *bytes.Buffer) {
	t.Helper()
	var output bytes.Buffer
	cmd := newRoot()
	cmd.SetOut(&output)
	cmd.SetErr(&output)
	cmd.SetContext(t.Context())
	return cmd, &output
}

func TestLogin(t *testing.T) {
	g := serve(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)
		assert.Equal(t, "/v1/auth", r.URL.Path)
		assert.Empty(t, r.Header.Get("Authorization"))
		var got factors
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&got))
		assert.Equal(t, factors{sampleCode, "001234"}, got)
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": sampleKey, "expires_in": 3600})
	})
	cmd, output := command(t)
	require.NoError(t, login(cmd, g, prompts(t, sampleCode, "001234")))
	assert.NotContains(t, output.String(), sampleKey)
	dir, err := folder()
	require.NoError(t, err)
	files, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Len(t, files, 2)
	for _, file := range files {
		data, err := os.ReadFile(filepath.Join(dir, file.Name()))
		require.NoError(t, err)
		assert.NotContains(t, string(data), sampleCode)
		if runtime.GOOS != "windows" {
			info, err := file.Info()
			require.NoError(t, err)
			assert.Equal(t, os.FileMode(0600), info.Mode().Perm())
		}
	}
	t.Setenv("GULOVAR_BASE_URL", "")
	status, _ := execute(t, 0, "", "auth", "status")
	assert.Contains(t, status, string(g))
	assert.NotContains(t, status, sampleKey)
	key, _ := execute(t, 0, "", "api-key")
	assert.Equal(t, sampleKey+"\n", key)
	execute(t, 0, "", "auth", "logout")
	execute(t, 0, "", "auth", "logout")
	assert.NoFileExists(t, filepath.Join(dir, "api-key"))
	assert.NoFileExists(t, filepath.Join(dir, "session.json"))
}

func TestSessionScope(t *testing.T) {
	dir := isolate(t)
	const g gateway = "https://one.example"
	require.NoError(t, saveSession(g, sampleKey, time.Now().Add(time.Hour)))
	t.Setenv("GULOVAR_BASE_URL", "https://other.example")
	execute(t, 1, "", "api-key")
	t.Setenv("GULOVAR_BASE_URL", string(g))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "api-key"), []byte(strings.ReplaceAll(sampleKey, "a", "b")), 0600))
	execute(t, 1, "", "api-key")
	require.NoError(t, saveSession(g, sampleKey, time.Now().Add(-time.Minute)))
	execute(t, 1, "", "auth", "status")
}

func TestRejectUnsafeAddress(t *testing.T) {
	isolate(t)
	for _, value := range []string{"http://example.org", "https://user@host", "https://host/foo", "https://host/v1?foo", "https://host/#x"} {
		t.Run(value, func(t *testing.T) {
			t.Setenv("GULOVAR_BASE_URL", value)
			execute(t, 2, "", "auth", "login")
			_, err := server()
			require.Error(t, err)
		})
	}
}

func TestLoginRejectsPipedFactors(t *testing.T) {
	isolate(t)
	t.Setenv("GULOVAR_BASE_URL", "https://example.com/v1")
	_, stderr := execute(t, 2, sampleCode+"\n123456\n", "auth", "login")
	assert.Contains(t, stderr, "needs a terminal")
}

func TestLoginRefusesRedirect(t *testing.T) {
	g := serve(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v1/auth", r.URL.Path)
		http.Redirect(w, r, "/other", http.StatusTemporaryRedirect)
	})
	cmd, _ := command(t)
	err := login(cmd, g, prompts(t, sampleCode, "012345"))
	require.ErrorContains(t, err, "307")
	execute(t, 1, "", "api-key")
}

func TestDefaultGateway(t *testing.T) {
	isolate(t)
	g, err := server()
	require.NoError(t, err)
	assert.Equal(t, gateway("https://api.gulovar.com"), g)
	help, _ := execute(t, 0, "", "--help")
	assert.Contains(t, help, "https://api.gulovar.com/v1")
	require.NoError(t, saveSession(g, sampleKey, time.Now().Add(time.Hour)))
	key, _ := execute(t, 0, "", "api-key")
	assert.Equal(t, sampleKey+"\n", key)
	t.Setenv("GULOVAR_BASE_URL", "http://localhost:5173/v1")
	execute(t, 1, "", "api-key")
	local, err := server()
	require.NoError(t, err)
	assert.Equal(t, gateway("http://localhost:5173"), local)
}

// Copyright Gulovar 2026
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const defaultBaseURL = "https://api.gulovar.com/v1"

// Both the wallet and inference APIs live at the same origin.
type gateway string

func server() (gateway, error) {
	address := os.Getenv("GULOVAR_BASE_URL")
	if address == "" {
		saved, err := loadSession()
		if err != nil {
			return "", err
		}
		address = string(saved.Origin)
	}
	if address == "" {
		address = defaultBaseURL
	}
	u, err := url.Parse(address)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || strings.Contains(address, "#") || (u.Path != "" && u.Path != "/" && u.Path != "/v1" && u.Path != "/v1/") {
		return "", usage("GULOVAR_BASE_URL must contain only the server address and optional /v1")
	}
	host := strings.ToLower(u.Hostname())
	local := host == "localhost" || host == "127.0.0.1" || host == "::1"
	if u.Scheme != "https" && (!local || u.Scheme != "http") {
		return "", usage("GULOVAR_BASE_URL must use HTTPS except on localhost")
	}
	return gateway(u.Scheme + "://" + strings.ToLower(u.Host)), nil
}

const maxRequest = 256 << 10

var errInvalidResponse = errors.New("unexpected server response. Check GULOVAR_BASE_URL")

func (g gateway) call(ctx context.Context, path, token string, body, result any) error {
	method := http.MethodGet
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return err
		}
		if len(data) > maxRequest {
			return usage("request exceeds 256 KiB")
		}
		method = http.MethodPost
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, string(g)+path, reader)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	client := http.Client{
		Timeout:       30 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	if path == chatPath {
		client.Timeout = 130 * time.Second
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("contact %s: %w", g, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		docs := string(g)
		if docs+"/v1" == defaultBaseURL {
			docs = "https://gulovar.com"
		}
		return fmt.Errorf("%s (%d)\n%s/docs/errors", failure(path, resp.StatusCode), resp.StatusCode, docs)
	}
	const limit = 8 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return fmt.Errorf("read server response: %w", err)
	}
	if len(data) > limit || json.Unmarshal(data, result) != nil {
		return errInvalidResponse
	}
	return nil
}

// Never echo a server error body. It may contain credentials or prompt text.
func failure(path string, status int) string {
	switch status {
	case 400:
		return "check the model ID and request parameters"
	case 401:
		if path == chatPath {
			return "your API key is invalid or expired. Run gulovar auth login"
		}
		return "check your access code and use a new authenticator code"
	case 402:
		return "not enough credit. Lower --max-tokens or add credit"
	case 413:
		return "request exceeds 256 KiB"
	case 502:
		return "the model could not answer. Try another model"
	case 503:
		return "no model is running on this server"
	case 409:
		return "wait for the active chat request to finish"
	case 429:
		if path == chatPath {
			return "another request is still running on this wallet"
		}
		return "too many attempts. Wait a minute and try again"
	default:
		return "request failed"
	}
}

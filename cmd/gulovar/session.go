// Copyright Gulovar 2026
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"time"
)

var (
	keyPattern   = regexp.MustCompile(`^gv1_[a-zA-Z0-9_-]{43}$`)
	errSignedOut = errors.New("you are not signed in. Run gulovar auth login")
)

// Keep the separate key file and millisecond timestamp used by the website CLI.
type session struct {
	Origin  gateway `json:"origin"`
	Expires int64   `json:"expires"`
	KeyHash string  `json:"keyHash,omitempty"`
}

func folder() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(home, ".gulovar")
	info, err := os.Lstat(dir)
	if errors.Is(err, os.ErrNotExist) {
		return dir, nil
	}
	if err != nil {
		return "", err
	}
	if !info.IsDir() || info.Mode().Perm()&0022 != 0 && runtime.GOOS != "windows" {
		return "", errors.New("expected a private directory at ~/.gulovar")
	}
	return dir, nil
}

func loadSession() (session, error) {
	dir, err := folder()
	if err != nil {
		return session{}, err
	}
	data, err := os.ReadFile(filepath.Join(dir, "session.json"))
	if errors.Is(err, os.ErrNotExist) {
		return session{}, nil
	}
	if err != nil {
		return session{}, err
	}
	var s session
	if json.Unmarshal(data, &s) != nil {
		return session{}, errSignedOut
	}
	return s, nil
}

func (g gateway) credentials() (string, time.Time, error) {
	s, err := loadSession()
	if err != nil {
		return "", time.Time{}, err
	}
	until := time.UnixMilli(s.Expires)
	if g != s.Origin || !time.Now().Before(until) {
		return "", time.Time{}, errSignedOut
	}
	dir, err := folder()
	if err != nil {
		return "", time.Time{}, err
	}
	key, err := os.ReadFile(filepath.Join(dir, "api-key"))
	if err != nil || !keyPattern.Match(key) {
		return "", time.Time{}, errSignedOut
	}
	// Detect a concurrent or interrupted login to a different server.
	if s.KeyHash != "" && s.KeyHash != fmt.Sprintf("%x", sha256.Sum256(key)) {
		return "", time.Time{}, errSignedOut
	}
	return string(key), until, nil
}

func saveSession(g gateway, key string, until time.Time) error {
	dir, err := folder()
	if err != nil {
		return err
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	s := session{g, until.UnixMilli(), fmt.Sprintf("%x", sha256.Sum256([]byte(key)))}
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	if err = replaceFile(dir, "session.json", data); err != nil {
		return err
	}
	return replaceFile(dir, "api-key", []byte(key))
}

func replaceFile(dir, name string, data []byte) error {
	f, err := os.CreateTemp(dir, ".login-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	_, err = f.Write(data)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), filepath.Join(dir, name))
}

func forget() error {
	dir, err := folder()
	if err != nil {
		return err
	}
	for _, name := range []string{"api-key", "session.json"} {
		if err = os.Remove(filepath.Join(dir, name)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

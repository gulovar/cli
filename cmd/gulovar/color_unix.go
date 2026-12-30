// Copyright Gulovar 2026
// SPDX-License-Identifier: GPL-3.0-only

//go:build !windows

package main

import "os"

func enableColor(*os.File) func() { return func() {} }

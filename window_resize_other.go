// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !linux

package main

import "unsafe"

func beginNativeResize(window unsafe.Pointer, direction string) bool {
	return false
}

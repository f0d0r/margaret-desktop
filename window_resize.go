// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// WindowResizeService starts native window resizing for the custom frameless
// title bar edges.
type WindowResizeService struct {
	window *application.WebviewWindow
}

func NewWindowResizeService() *WindowResizeService {
	return &WindowResizeService{}
}

func (s *WindowResizeService) attach(window *application.WebviewWindow) {
	s.window = window
}

func (s *WindowResizeService) BeginResize(direction string) error {
	if s.window == nil {
		return fmt.Errorf("window is not attached")
	}
	nativeWindow := s.window.NativeWindow()
	if nativeWindow == nil {
		return fmt.Errorf("native window is not available")
	}
	if !beginNativeResize(nativeWindow, direction) {
		return fmt.Errorf("begin native resize %q", direction)
	}
	return nil
}

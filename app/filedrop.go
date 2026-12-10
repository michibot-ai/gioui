// SPDX-License-Identifier: Unlicense OR MIT

package app

import "gioui.org/f32"

// FileDropEvent is sent to the application when files are dropped on the window from the platform's
// file manager (Explorer on Windows). Position is the drop point in window coordinates; Paths are the
// dropped files as the platform named them.
//
// This is the notepad-go fork's own event (v0.10.3-np3). Upstream Gio v0.10.3 has no Windows file-drop
// receiver at all, and its input router delivers a platform transfer.DataEvent only to a clipboard
// reader — so a drop is surfaced on the window's event loop instead of as a transfer event.
type FileDropEvent struct {
	Position f32.Point
	Paths    []string
}

func (FileDropEvent) ImplementsEvent() {}

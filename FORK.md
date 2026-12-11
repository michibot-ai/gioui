# gioui.org fork for notepad-go

This is a fork of `gioui.org` v0.10.3 used by
[notepad-go](https://github.com/michibot-ai/notepad-go) through a `replace`
directive in that repository's `go.mod`.

## Why

On Windows, the Japanese IME preedit accumulated instead of replacing itself:
typing `konnnichiha` rendered `こここんこん…` instead of `こんにちは`.

Root cause: `app/os_windows.go` handled `WM_IME_COMPOSITION`/`GCS_COMPSTR` by
shrinking the composing range to the current clause start (`GCS_DELTASTART`)
and then reusing that shrunk range as the range the *next* preedit update
replaces. So each keystroke replaced only the last clause and re-inserted the
whole preedit.

## The change

`app/os_windows.go`: keep the composing range over the whole preedit. The
`GCS_DELTASTART` clause offset is no longer applied to the range used for
replacement or for `SetComposingRegion`; it is treated as display-only. With
the full range, the editor state Gio keeps (`imeState`) and the application's
text stay in step, so `shouldCancelComposition` no longer fires on every
keystroke and the IME composes normally.

This is a local workaround. If upstream Gio fixes the same behaviour (by
tracking the clause range separately from the replacement range), this fork
can be dropped and the `replace` removed.

## The second change (np2): X11 shortcuts while a preedit is open

On X11 the driver handed every key press to IBus first and dropped it when the
engine reported that it had handled the key (`app/os_x11.go`:
`if handledByIME { ... }` / `if !handledByIME { deliver }`). ibus-kkc claims
*every* key press while a preedit is open, so while composing no shortcut
reached the application at all — `Ctrl+S`, `Ctrl+F` and `Ctrl+A` were all lost
(notepad-go filed it as U-LNX-5; the same keys arrive with the engine off).

`app/os_x11.go`: deliver the key to the application as well when a command
modifier is down (`Ctrl`, `Alt`, `Super`). Nothing is taken away from the IME —
it still sees the key — and AltGr text entry is unaffected because AltGr sets a
level rather than one of those modifiers. Measured after the change, with a
preedit open (a lone `k` left as composing text): `Ctrl+S` reached the
application and saved, `Ctrl+F` opened the find bar, and `Escape` then removed
the preedit — which is what proves it had been composing. Composition,
conversion (`Space` -> `日本語`) and commit (`Enter`) still work, and with the
engine off ASCII arrives unchanged.

## The third change (np3): files dropped from Explorer on Windows

Upstream Gio v0.10.3 has no Windows file-drop receiver at all: `IDropTarget`,
`RegisterDragDrop`, `WM_DROPFILES`, `DragAcceptFiles` and `CF_HDROP` appear
nowhere in the module, so a file dragged from Explorer onto a window did
nothing. Windows sends `WM_DROPFILES`; the window now calls `DragAcceptFiles`,
answers `WM_DROPFILES` by reading the dropped names (`DragQueryFile`) and posts
an `app.FileDropEvent` (position plus paths) on the window's own event loop.

`FileDropEvent` is the fork's own event, not a `transfer.DataEvent`. v0.10.3's
input router delivers a platform-originated `transfer.DataEvent` only to a
clipboard reader (`clipboardQueue.Push` hands it to the tags that issued a
`clipboard.ReadCmd`), so a drop could not reach an ordinary `transfer.Target`.
Upstream fixed this after v0.10.3 by adding `input.DropEvent` and
`Router.AcceptsTransfer`; np3 carries the smaller app-level event instead,
which keeps the change inside `app`.

`app/internal/windows` gains the shell32 entry points (`DragAcceptFiles`,
`DragQueryFileW`, `DragQueryPoint`, `DragFinish`) and `WM_DROPFILES`.

## The fourth change (np4): mouse drag movement on Windows

On some Windows configurations the OS does not promote mouse *movement* to
`WM_POINTERUPDATE`, even though `EnableMouseInPointer(1)` is in effect and the
button changes still arrive as `WM_POINTERDOWN`/`WM_POINTERUP`. A drag then
reaches the window only as legacy `WM_MOUSEMOVE`, which Gio does not read at
all, so `gesture.Drag` is handed the press and the release and nothing between:
in notepad-go the vertical scrollbar thumb jumped to the release position
instead of following the pointer (`U-DESK-37`).

`app/os_windows.go`: remember the pointer id of the mouse contact on
`WM_POINTERDOWN` and clear it on `WM_POINTERUP`/`WM_POINTERCAPTURECHANGED`, then
answer `WM_MOUSEMOVE` while the left button is down by feeding a `pointer.Move`
for that id. `WM_MOUSEMOVE` coordinates are already client coordinates, unlike
`WM_POINTER` ones, so they are used as-is. Nothing is removed: on a machine that
does promote movement to `WM_POINTERUPDATE`, this only adds a second `Move` at
the same position, which a position-based consumer such as `gesture.Drag` reads
as no change.

Measured on the VMware guest that shows the fault (SendInput drag, ~2.5s): the
window received `WM_POINTERDOWN` (582), forty `WM_MOUSEMOVE` (0x200) with moving
coordinates, a single `WM_POINTERUPDATE` (581) still at the press point, and
`WM_POINTERUP` (583). Before the change `gesture.Drag` reported one `Drag` event
at the press point; after it reported the whole path (positions 173 -> ... ->
573). `app/internal/windows/windows.go` gains the `MK_LBUTTON` flag.

## The fifth change (np5): IME diagnosis logging

Not a behaviour change: a measurement build for notepad-go `U-MOB-14` (a Japanese preedit committing
in the middle of a conversion). With `-tags imelog` the fork logs, on logcat:

- `NPIME BRANCH=1 restartInput …` / `NPIME BRANCH=2 clearComposing …` from
  `window.EditorStateChanged`, with the old/new snippet (range, rune length, content hash) and the
  selection range (`app/diag_ime.go`, `app/os_android.go`);
- `NPIME <method> …` for the `InputConnection` calls Gboard makes (`onCreateInputConnection`,
  `restartInput`, `updateSelection`, `beginBatchEdit`, `endBatchEdit`, `commitText`,
  `setComposingText`, `setComposingRegion`, `finishComposingText`, `setSelection`, `sendKeyEvent`,
  `getTextBefore/AfterCursor`, `deleteSurroundingText*`) (`app/GioView.java`).

Without the `imelog` tag the Go side compiles to no-ops (`app/diag_ime_off.go`) and behaves exactly
as np4. The Java logging is unconditional (Java has no build tags), so np5 is a **diagnostic tag
only**: notepad-go's `main` stays on np4 and only the throwaway branch `diag/u-mob-14-ime` replaces
with np5.

## The sixth change (np6): do not restart the input method while it is composing

`app/os_android.go`: on a snippet change, `EditorStateChanged` used to always call `restartInput()`.
On Android that closes the `InputConnection`, and Gboard ends the preedit as a result, so a Japanese
conversion committed on the first candidate and the candidate list was lost (notepad-go `U-MOB-14`;
the np5 diagnosis build showed `BRANCH=1 restartInput` right after a `setComposingText`, followed by
the IME's `finishComposingText`). While a composition is open (`new.compose.Start != -1`) the method
already knows the text it just changed, so the change now reports the selection (`updateSelection`)
instead of restarting. A snippet change with no composition still restarts, which is the case the
restart exists for.

## Version

Tagged `v0.10.3-np1` from upstream v0.10.3 with only `app/os_windows.go` changed;
`v0.10.3-np2` adds the X11 change above, so np2 differs from np1 in `app/os_x11.go` only;
`v0.10.3-np3` adds the Windows file drop above (`app/filedrop.go`, `app/os_windows.go`,
`app/window.go`, `app/internal/windows/windows.go`) on top of np2;
`v0.10.3-np4` adds the Windows mouse-drag movement bridge above (`app/os_windows.go`,
`app/internal/windows/windows.go`) on top of np3;
`v0.10.3-np5` adds the `imelog` IME diagnosis logging above on top of np4 (`app/diag_ime.go`,
`app/diag_ime_off.go`, `app/os_android.go`, `app/GioView.java`); it is a measurement build, not a
behaviour fix.
`v0.10.3-np6` adds the composition-aware restart above (`app/os_android.go`) on top of np5.
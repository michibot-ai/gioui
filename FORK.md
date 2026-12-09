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

## Version

Tagged `v0.10.3-np1` from upstream v0.10.3 with only `app/os_windows.go` changed;
`v0.10.3-np2` adds the X11 change above, so np2 differs from np1 in `app/os_x11.go` only.
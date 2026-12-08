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

## Version

Tagged `v0.10.3-np1` from upstream v0.10.3. Only `app/os_windows.go` differs.
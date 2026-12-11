//go:build imelog

// A measurement build of the fork, not code that ships: it says on logcat which branch of
// window.EditorStateChanged runs and what the input method's InputConnection is called with. Used to
// place U-MOB-14 (a Japanese preedit committing in the middle of a conversion) in notepad-go. Read with
//
//	adb logcat -G 8M; adb logcat -c; <the gesture>; adb logcat -d | grep -E 'NPIME|NPEDIT'
//
// Built with `-tags gui,imelog`; without `imelog` this file is not compiled and the fork behaves
// exactly as np4.
package app

import (
	"fmt"
	"hash/fnv"
	"log"

	"gioui.org/io/key"
)

const imeDiagOn = true

func imeDiag(format string, args ...any) { log.Printf("NPIME "+format, args...) }

// imeSnipDesc describes a snippet by range, rune length and content hash. The hash is what separates
// "the text the input method reads changed" from "only the range moved".
func imeSnipDesc(s key.Snippet) string {
	h := fnv.New32a()
	h.Write([]byte(s.Text))
	return fmt.Sprintf("%d..%d len=%d hash=%08x", s.Range.Start, s.Range.End, len([]rune(s.Text)), h.Sum32())
}

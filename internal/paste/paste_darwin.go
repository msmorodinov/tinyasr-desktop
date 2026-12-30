// Package paste sends only to the process and focus captured at press time.
package paste

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework AppKit -framework ApplicationServices
#include <stdlib.h>
#include "target_darwin.h"
*/
import "C"

import (
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf16"
	"unsafe"
)

var ErrFocus = errors.New("вставка отменена: проверьте фокус окна")

type Target struct {
	ref       *C.Destination
	unchanged func() bool
}

func Capture(unchanged func() bool) *Target {
	return &Target{C.captureDestination(), unchanged}
}

func (t *Target) Close() {
	C.freeDestination(t.ref)
	t.ref = nil
}

func singleLine(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
			return ' '
		}
		return r
	}, text)
}

func (t *Target) send(key int, units []uint16, saved *C.SavedBoard) error {
	var p *C.uint16_t
	if len(units) > 0 {
		p = (*C.uint16_t)(&units[0])
	}
	if t.ref == nil || !t.unchanged() || C.sendToDestination(t.ref, C.int(key), p, C.int(len(units)), saved) == 0 {
		return ErrFocus
	}
	return nil
}

func (t *Target) Type(text string) error {
	units := utf16.Encode([]rune(singleLine(text)))
	for len(units) > 0 {
		n := min(20, len(units))
		if n < len(units) && utf16.IsSurrogate(rune(units[n-1])) && units[n-1] < 0xDC00 {
			n--
		}
		if err := t.send(0, units[:n], nil); err != nil {
			return err
		}
		units = units[n:]
		time.Sleep(3 * time.Millisecond)
	}
	return nil
}

func (t *Target) Erase(n int) error {
	for range n {
		if err := t.send(51, nil, nil); err != nil {
			return err
		}
		time.Sleep(time.Millisecond)
	}
	return nil
}

func (t *Target) Text(text string) error {
	text = strings.TrimSpace(singleLine(text))
	if text == "" {
		return nil
	}
	if t.ref == nil || !t.unchanged() {
		return ErrFocus
	}
	s := C.CString(text)
	defer C.free(unsafe.Pointer(s))
	saved := C.stageText(s)
	if saved == nil {
		return errors.New("буфер обмена недоступен, вставка отменена")
	}
	err := t.send(9, nil, saved) // Command-V, never Return
	if err == nil {
		time.Sleep(500 * time.Millisecond)
	}
	if C.restoreBoard(saved) == 0 {
		return errors.New("не удалось восстановить буфер обмена")
	}
	return err
}

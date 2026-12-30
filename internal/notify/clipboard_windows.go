//go:build windows

package notify

import (
	"context"
	"fmt"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const (
	cfUnicodeText = 13
	gmemMoveable  = 0x0002
)

var (
	user32           = syscall.NewLazyDLL("user32.dll")
	kernel32         = syscall.NewLazyDLL("kernel32.dll")
	openClipboard    = user32.NewProc("OpenClipboard")
	emptyClipboard   = user32.NewProc("EmptyClipboard")
	setClipboardData = user32.NewProc("SetClipboardData")
	closeClipboard   = user32.NewProc("CloseClipboard")
	globalAlloc      = kernel32.NewProc("GlobalAlloc")
	globalLock       = kernel32.NewProc("GlobalLock")
	globalUnlock     = kernel32.NewProc("GlobalUnlock")
	globalFree       = kernel32.NewProc("GlobalFree")
	rtlMoveMemory    = kernel32.NewProc("RtlMoveMemory")
)

// copyToSystemClipboard writes UTF-16 text directly through Win32 clipboard APIs
// so copying never spawns a child console process or steals/hides the terminal window.
func copyToSystemClipboard(ctx context.Context, text string) error {
	clean := strings.ReplaceAll(text, "\x00", "")
	utf16, err := syscall.UTF16FromString(clean)
	if err != nil {
		return fmt.Errorf("encode clipboard text: %w", err)
	}
	byteLen := uintptr(len(utf16) * 2)

	hMem, _, allocErr := globalAlloc.Call(gmemMoveable, byteLen)
	if hMem == 0 {
		return fmt.Errorf("GlobalAlloc failed: %w", allocErr)
	}

	ptr, _, lockErr := globalLock.Call(hMem)
	if ptr == 0 {
		_, _, _ = globalFree.Call(hMem)
		return fmt.Errorf("GlobalLock failed: %w", lockErr)
	}
	_, _, _ = rtlMoveMemory.Call(ptr, uintptr(unsafe.Pointer(&utf16[0])), byteLen)
	_, _, _ = globalUnlock.Call(hMem)

	var opened uintptr
	var openErr error
	for i := 0; i < 10; i++ {
		if err := ctx.Err(); err != nil {
			_, _, _ = globalFree.Call(hMem)
			return err
		}
		opened, _, openErr = openClipboard.Call(0)
		if opened != 0 {
			break
		}
		select {
		case <-ctx.Done():
			_, _, _ = globalFree.Call(hMem)
			return ctx.Err()
		case <-time.After(10 * time.Millisecond):
		}
	}
	if opened == 0 {
		_, _, _ = globalFree.Call(hMem)
		return fmt.Errorf("OpenClipboard failed: %w", openErr)
	}
	defer func() { _, _, _ = closeClipboard.Call() }()

	_, _, _ = emptyClipboard.Call()
	r, _, setErr := setClipboardData.Call(cfUnicodeText, hMem)
	if r == 0 {
		_, _, _ = globalFree.Call(hMem)
		return fmt.Errorf("SetClipboardData failed: %w", setErr)
	}
	// Ownership of hMem transfers to Windows after SetClipboardData succeeds.
	return nil
}

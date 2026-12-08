//go:build windows

package sensor

import (
	"syscall"
	"unsafe"
)

// Small shared wrappers so each sensor file does not re-declare the same
// syscall plumbing.

func newLazyDLL(name string) *syscall.LazyDLL { return syscall.NewLazyDLL(name) }

func utf16ToString(b []uint16) string { return syscall.UTF16ToString(b) }

const processQueryLimitedInformation = 0x1000
const processVMRead = 0x0010

var procOpenProcess = kernel32.NewProc("OpenProcess")

// openProcessQuery asks for the least access that still answers the question.
// PROCESS_QUERY_LIMITED_INFORMATION is available unelevated for far more
// processes than PROCESS_QUERY_INFORMATION, which matters because the ghost
// never elevates.
func openProcessQuery(pid uint32) (syscall.Handle, error) {
	h, _, err := procOpenProcess.Call(
		uintptr(processQueryLimitedInformation|processVMRead), 0, uintptr(pid))
	if h == 0 {
		return 0, err
	}
	return syscall.Handle(h), nil
}

func closeHandle(h syscall.Handle) { syscall.CloseHandle(h) }

var _ = unsafe.Pointer(nil)

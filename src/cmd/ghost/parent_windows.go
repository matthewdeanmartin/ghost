//go:build windows

package main

import (
	"context"
	"os"
	"strings"
	"syscall"
	"unsafe"
)

// followHostedParent ties this process's life to conhost's when the ghost runs
// under `conhost --headless` (the logon tasks). Without it, `schtasks /End`
// kills conhost and leaves `ghost serve` orphaned, still holding its port, so
// a restart after an upgrade silently keeps serving the old binary. Found
// that way on 2026-12-09.
//
// Only a conhost parent is followed: a terminal or a detached Start-Process
// launch must keep working as before.
func followHostedParent(ctx context.Context) context.Context {
	ppid, name, ok := parentOf(uint32(os.Getpid()))
	if !ok || !strings.EqualFold(name, "conhost.exe") {
		return ctx
	}
	const synchronize = 0x00100000
	h, err := syscall.OpenProcess(synchronize, false, ppid)
	if err != nil {
		return ctx
	}
	ctx, cancel := context.WithCancel(ctx)
	go func() {
		defer syscall.CloseHandle(h)
		syscall.WaitForSingleObject(h, syscall.INFINITE)
		cancel()
	}()
	return ctx
}

func parentOf(pid uint32) (uint32, string, bool) {
	snap, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return 0, "", false
	}
	defer syscall.CloseHandle(snap)
	var e syscall.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	var ppid uint32
	found := false
	for err = syscall.Process32First(snap, &e); err == nil; err = syscall.Process32Next(snap, &e) {
		if e.ProcessID == pid {
			ppid, found = e.ParentProcessID, true
			break
		}
	}
	if !found {
		return 0, "", false
	}
	e.Size = uint32(unsafe.Sizeof(e))
	for err = syscall.Process32First(snap, &e); err == nil; err = syscall.Process32Next(snap, &e) {
		if e.ProcessID == ppid {
			return ppid, syscall.UTF16ToString(e.ExeFile[:]), true
		}
	}
	return 0, "", false
}

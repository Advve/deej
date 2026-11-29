package util

import (
	"fmt"
	"sync"
	"syscall"
	"time"

	"github.com/lxn/win"
	"github.com/mitchellh/go-ps"
)

const (
	getCurrentWindowInternalCooldown = time.Millisecond * 350
)

var (
	// guards everything below: the cache, and the state the child-window callback writes into
	currentWindowLock sync.Mutex

	lastGetCurrentWindowResult []string
	lastGetCurrentWindowCall   = time.Now()

	enumOwnerPID uint32
	enumResult   []string

	// Created once, on purpose. Go on Windows has room for only about 2000 callbacks per process
	// and never frees one, so a callback made per call (from a closure, which is a new function
	// value every time) killed deej with "fatal error: too many callback functions" ~66 minutes
	// in, as the display keepalive asks for the foreground window every 2 seconds.
	enumChildWindowsCallback = syscall.NewCallback(func(childHWND win.HWND, _ uintptr) uintptr {

		// get the child window's real PID
		var childPID uint32
		win.GetWindowThreadProcessId(childHWND, &childPID)

		// compare it to the parent's - if they're different, add the child window's process to our list of process names
		if childPID != enumOwnerPID {

			// warning: this can silently fail, needs to be tested more thoroughly and possibly reverted in the future
			actualProcess, err := ps.FindProcess(int(childPID))
			if err == nil && actualProcess != nil {
				enumResult = append(enumResult, actualProcess.Executable())
			}
		}

		// indicates to the system to keep iterating
		return 1
	})
)

func getCurrentWindowProcessNames() ([]string, error) {
	currentWindowLock.Lock()
	defer currentWindowLock.Unlock()

	// apply an internal cooldown on this function to avoid calling windows API functions too frequently.
	// return a cached value during that cooldown
	now := time.Now()
	if lastGetCurrentWindowCall.Add(getCurrentWindowInternalCooldown).After(now) {
		return lastGetCurrentWindowResult, nil
	}

	lastGetCurrentWindowCall = now

	// the logic of this implementation is a bit convoluted because of the way UWP apps
	// (also known as "modern win 10 apps" or "microsoft store apps") work.
	// these are rendered in a parent container by the name of ApplicationFrameHost.exe.
	// when windows's GetForegroundWindow is called, it returns the window owned by that parent process.
	// so whenever we get that, we need to go and look through its child windows until we find one with a different PID.
	// this behavior is most common with UWP, but it actually applies to any "container" process:
	// an acceptable approach is to return a slice of possible process names that could be the "right" one, looking
	// them up is fairly cheap and covers the most bases for apps that hide their audio-playing inside another process
	// (like steam, and the league client, and any UWP app)

	// get the current foreground window
	hwnd := win.GetForegroundWindow()
	var ownerPID uint32

	// get its PID and put it in our window info struct
	win.GetWindowThreadProcessId(hwnd, &ownerPID)

	// check for system PID (0)
	if ownerPID == 0 {
		return nil, nil
	}

	// find the process name corresponding to the parent PID
	process, err := ps.FindProcess(int(ownerPID))
	if err != nil {
		return nil, fmt.Errorf("get parent process for pid %d: %w", ownerPID, err)
	}
	if process == nil {
		return nil, nil // it exited in the meantime
	}

	// add it to our result slice, then iterate its child windows, adding their names too.
	// EnumChildWindows calls the callback synchronously, so these globals are only used here
	enumOwnerPID = ownerPID
	enumResult = []string{process.Executable()}
	win.EnumChildWindows(hwnd, enumChildWindowsCallback, 0)

	result := enumResult
	enumResult = nil

	// cache & return whichever executable names we ended up with
	lastGetCurrentWindowResult = result
	return result, nil
}

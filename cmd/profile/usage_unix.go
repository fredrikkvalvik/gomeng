//go:build darwin || linux

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// processorTimes returns how long processors have worked for the editor, which is this process,
// and for the game, which is what it has started.
func processorTimes() (editor, game time.Duration, err error) {
	var used syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &used); err != nil {
		return 0, 0, err
	}
	editor = time.Duration(used.Utime.Nano() + used.Stime.Nano())
	if runtime.GOOS == "linux" {
		game, err = timeInProc()
	} else {
		game, err = timeInPs()
	}
	return editor, game, err
}

// timeInPs asks ps, which on macOS says hundredths of a second.
func timeInPs() (total time.Duration, err error) {
	out, err := exec.Command("ps", "-A", "-o", "ppid=,time=").Output()
	if err != nil {
		return 0, fmt.Errorf("ps: %w", err)
	}
	for line := range strings.Lines(string(out)) {
		var parent, minutes int
		var seconds float64
		if _, err := fmt.Sscanf(line, "%d %d:%f", &parent, &minutes, &seconds); err == nil && parent == os.Getpid() {
			total += time.Duration(minutes)*time.Minute + time.Duration(seconds*float64(time.Second))
		}
	}
	return total, nil
}

// timeInProc reads what Linux says about each process, because ps says only whole seconds there.
func timeInProc() (total time.Duration, err error) {
	const tick = 10 * time.Millisecond
	files, err := filepath.Glob("/proc/[0-9]*/stat")
	for _, file := range files {
		text, err := os.ReadFile(file)
		if err != nil {
			continue // it has just ended
		}
		// The name is in brackets, and can have anything in it. The parent is the second field
		// after it, and the times in the program and in the system are the 12th and 13th.
		fields := strings.Fields(string(text[strings.LastIndexByte(string(text), ')')+1:]))
		if len(fields) < 13 || fields[1] != strconv.Itoa(os.Getpid()) {
			continue
		}
		for _, field := range fields[11:13] {
			ticks, _ := strconv.Atoi(field) // it is always a number
			total += time.Duration(ticks) * tick
		}
	}
	return total, err
}

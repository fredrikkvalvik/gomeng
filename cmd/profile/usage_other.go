//go:build !darwin && !linux

package main

import (
	"errors"
	"time"
)

func processorTimes() (editor, game time.Duration, err error) {
	return 0, 0, errors.New("measuring works only on macOS and Linux")
}

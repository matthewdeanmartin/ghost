//go:build !windows

package main

import "errors"

func openMeter(pid uint32) (meter, func(), error) {
	return nil, nil, errors.New("server counters require Windows")
}

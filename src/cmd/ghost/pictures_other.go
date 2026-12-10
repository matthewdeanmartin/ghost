//go:build !windows

package main

import "errors"

func picturesFolder() (string, error) { return "", errors.New("the Pictures job requires Windows") }

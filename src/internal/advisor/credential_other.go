//go:build !windows && !linux

package advisor

func Ready() bool                 { return false }
func credential() ([]byte, error) { return nil, unavailable }

func SaveKey([]byte) error { return unavailable }

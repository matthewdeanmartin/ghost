//go:build !windows

package sensor

func ServerMemory(string) (int, int, int, int) { return 0, 0, 0, 0 }

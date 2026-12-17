//go:build !windows && !linux

package xplore

func diskSpace(string) (total, free uint64) { return 0, 0 }

//go:build !linux && !windows

package service

func diskUsagePercent(path string) float64 { return -1 }

func memUsagePercent() float64 { return -1 }

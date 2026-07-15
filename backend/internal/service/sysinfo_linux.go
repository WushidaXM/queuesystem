//go:build linux

package service

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"syscall"
)

// diskUsagePercent 返回 path 所在文件系统的存储占用百分比，失败返回 -1
func diskUsagePercent(path string) float64 {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return -1
	}
	total := st.Blocks * uint64(st.Bsize)
	avail := st.Bavail * uint64(st.Bsize)
	if total == 0 {
		return -1
	}
	return float64(total-avail) / float64(total) * 100
}

// memUsagePercent 返回内存占用百分比（基于 /proc/meminfo 的 MemAvailable），失败返回 -1
func memUsagePercent() float64 {
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return -1
	}
	defer f.Close()
	var totalKB, availKB float64
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) < 2 {
			continue
		}
		v, _ := strconv.ParseFloat(fields[1], 64)
		switch fields[0] {
		case "MemTotal:":
			totalKB = v
		case "MemAvailable:":
			availKB = v
		}
	}
	if totalKB == 0 {
		return -1
	}
	return (totalKB - availKB) / totalKB * 100
}

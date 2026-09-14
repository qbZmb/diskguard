package main

import (
	"errors"
	"fmt"
	"syscall"
)

// Result describes one mount check.
type Result struct {
	Path        string
	TotalBytes  uint64
	FreeBytes   uint64
	UsedBytes   uint64
	UsedPercent float64
	Threshold   float64
	Exceeded    bool
}

// Evaluate turns raw statfs byte counts into a usage result.
func Evaluate(path string, total, free uint64, maxPercent float64) (Result, error) {
	if maxPercent <= 0 || maxPercent > 100 {
		return Result{}, errors.New("max percent must be greater than 0 and at most 100")
	}
	if total == 0 {
		return Result{}, errors.New("total bytes must be greater than zero")
	}
	if free > total {
		return Result{}, errors.New("free bytes cannot exceed total bytes")
	}
	used := total - free
	percent := float64(used) / float64(total) * 100
	return Result{
		Path:        path,
		TotalBytes:  total,
		FreeBytes:   free,
		UsedBytes:   used,
		UsedPercent: percent,
		Threshold:   maxPercent,
		Exceeded:    percent >= maxPercent,
	}, nil
}

// Check reads filesystem statistics for path and evaluates them.
func Check(path string, maxPercent float64) (Result, error) {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(path, &stat); err != nil {
		return Result{}, fmt.Errorf("statfs %s: %w", path, err)
	}
	blockSize := uint64(stat.Bsize)
	total := stat.Blocks * blockSize
	free := stat.Bavail * blockSize
	return Evaluate(path, total, free, maxPercent)
}

func (r Result) String() string {
	return fmt.Sprintf("%s: %.1f%% used (%s of %s), limit %.1f%%", r.Path, r.UsedPercent, formatBytes(r.UsedBytes), formatBytes(r.TotalBytes), r.Threshold)
}

func formatBytes(n uint64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := uint64(unit), 0
	for value := n / unit; value >= unit && exp < 5; value /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGTPE"[exp])
}

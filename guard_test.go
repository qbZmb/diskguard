package main

import (
	"math"
	"strings"
	"testing"
)

func TestEvaluate(t *testing.T) {
	tests := []struct {
		name      string
		path      string
		total     uint64
		free      uint64
		max       float64
		wantPct   float64
		wantOver  bool
		wantError bool
	}{
		{name: "below limit", path: "/data", total: 1000, free: 200, max: 85, wantPct: 80, wantOver: false},
		{name: "at limit", path: "/data", total: 1000, free: 150, max: 85, wantPct: 85, wantOver: true},
		{name: "above limit", path: "/var", total: 1000, free: 10, max: 85, wantPct: 99, wantOver: true},
		{name: "zero max", path: "/var", total: 1000, free: 10, max: 0, wantError: true},
		{name: "max over hundred", path: "/var", total: 1000, free: 10, max: 101, wantError: true},
		{name: "zero total", path: "/var", total: 0, free: 0, max: 85, wantError: true},
		{name: "free above total", path: "/var", total: 100, free: 101, max: 85, wantError: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Evaluate(tc.path, tc.total, tc.free, tc.max)
			if tc.wantError {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("Evaluate returned error: %v", err)
			}
			if math.Abs(got.UsedPercent-tc.wantPct) > 0.001 {
				t.Fatalf("UsedPercent = %.3f, want %.3f", got.UsedPercent, tc.wantPct)
			}
			if got.Exceeded != tc.wantOver {
				t.Fatalf("Exceeded = %v, want %v", got.Exceeded, tc.wantOver)
			}
			if got.UsedBytes != tc.total-tc.free {
				t.Fatalf("UsedBytes = %d, want %d", got.UsedBytes, tc.total-tc.free)
			}
		})
	}
}

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		path    string
		max     float64
		wantErr bool
	}{
		{name: "path before flag", args: []string{"/var", "--max", "90"}, path: "/var", max: 90},
		{name: "flag before path", args: []string{"--max", "75", "/home"}, path: "/home", max: 75},
		{name: "equals form", args: []string{"/data", "--max=88"}, path: "/data", max: 88},
		{name: "default limit", args: []string{"/"}, path: "/", max: 85},
		{name: "missing path", args: []string{"--max", "90"}, wantErr: true},
		{name: "bad percent", args: []string{"/var", "--max", "high"}, wantErr: true},
		{name: "out of range", args: []string{"/var", "--max", "0"}, wantErr: true},
		{name: "unknown flag", args: []string{"/var", "--quiet"}, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path, max, err := parseArgs(tc.args)
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("parseArgs returned error: %v", err)
			}
			if path != tc.path {
				t.Fatalf("path = %q, want %q", path, tc.path)
			}
			if max != tc.max {
				t.Fatalf("max = %v, want %v", max, tc.max)
			}
		})
	}
}

func TestRunRejectsMissingPath(t *testing.T) {
	var stdout, stderr strings.Builder
	code := run(nil, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "missing path") {
		t.Fatalf("stderr = %q, want missing path", stderr.String())
	}
}

func TestHelpExitsZero(t *testing.T) {
	var stdout, stderr strings.Builder
	code := run([]string{"--help"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if !strings.Contains(stdout.String(), "usage: diskguard") {
		t.Fatalf("stdout = %q, want usage text", stdout.String())
	}
}

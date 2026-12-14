package main

import "testing"

func TestFormatBytes(t *testing.T) {
	tests := []struct {
		name string
		in   uint64
		want string
	}{
		{name: "bytes", in: 512, want: "512 B"},
		{name: "kib", in: 2048, want: "2.0 KiB"},
		{name: "mib", in: 3 * 1024 * 1024, want: "3.0 MiB"},
		{name: "gib", in: 5 * 1024 * 1024 * 1024, want: "5.0 GiB"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := formatBytes(tc.in); got != tc.want {
				t.Fatalf("formatBytes(%d) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

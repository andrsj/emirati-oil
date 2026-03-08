package main

import (
	"fmt"
	"testing"
)

func TestEstimate(t *testing.T) {
	tests := []struct {
		name     string
		input    []uint
		expected uint
	}{
		{"PDF p. 3 - code example", []uint{33, 33, 5, 7}, 2},
		{"PDF p. 3 - picture", []uint{2, 0, 0, 2}, 4},
		{"PDF p. 2 - picture", []uint{3, 0, 2, 0, 4}, 7},
		{"PDF p. 1 - picture", []uint{0, 1, 0, 2, 1, 0, 1, 3, 2, 1, 2, 1}, 6},
		{"Simple pit", []uint{4, 2, 3}, 1},
		{"Slope", []uint{1, 2, 3, 4, 5}, 0},
		{"Deep lake", []uint{5, 1, 2, 1, 5}, 11},
		{"Asymmetric terrain", []uint{2, 1, 5, 0, 3}, 4},
		{"Multiple valleys", []uint{4, 1, 3, 2, 5, 1, 3}, 8},
		{"Flat bottom pit", []uint{3, 1, 1, 1, 3}, 6},
		{"Alternating peaks", []uint{1, 5, 2, 4, 2, 6, 2, 5, 1}, 10},
		{"Empty array", []uint{}, 0},
		{"Single element", []uint{5}, 0},
		{"Two elements", []uint{3, 3}, 0},
		{"Flat surface", []uint{3, 3, 3, 3}, 0},
		{"All zeros", []uint{0, 0, 0}, 0},
		{"Perfect pit", []uint{5, 0, 5}, 5},
		{"V-shape", []uint{5, 4, 3, 2, 1, 2, 3, 4, 5}, 16},
		{"Zigzag", []uint{1, 0, 1, 0, 1}, 2},
		{"Deep pit", []uint{100, 0, 100}, 100},
		{"Wide pit", []uint{3, 0, 0, 0, 3}, 9},
		{"Two lakes", []uint{5, 3, 1, 3, 5, 3, 1, 3, 5}, 16},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := estimate(tc.input)
			if result != tc.expected {
				t.Errorf("estimate(%v) = %d, want %d", tc.input, result, tc.expected)
			}
		})
	}
}

// goos: darwin
// goarch: arm64
// cpu: Apple M4 Pro
// BenchmarkEstimate-14    ~36 ns/op    192 B/op    2 allocs/op
func BenchmarkEstimate(b *testing.B) {
	input := []uint{0, 1, 0, 2, 1, 0, 1, 3, 2, 1, 2, 1}
	for b.Loop() {
		estimate(input)
	}
}

// Remark: I'll be honest with interviewers
// I have read the next for first time:
// - `https://go.dev/blog/examples`
// - `https://pkg.go.dev/testing#hdr-Examples`
// Just added for my satisfaction
func Example_estimate() {
	fmt.Println(estimate([]uint{0, 1, 0, 2, 1, 0, 1, 3, 2, 1, 2, 1}))
	// Output: 6
}

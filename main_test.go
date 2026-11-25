package main

import (
	"reflect"
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
	}{
		{name: "zero size", size: 0},
		{name: "negative size", size: -5},
		{name: "one element", size: 1},
		{name: "multiple elements", size: 100},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := generateRandomElements(test.size)

			if test.size <= 0 {
				if len(got) != 0 {
					t.Fatalf("expected an empty slice, got length %d", len(got))
				}
				return
			}

			if len(got) != test.size {
				t.Fatalf("expected length %d, got %d", test.size, len(got))
			}

			for index, value := range got {
				if value <= 0 {
					t.Errorf("element at index %d must be positive, got %d", index, value)
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{name: "nil slice", data: nil, want: 0},
		{name: "empty slice", data: []int{}, want: 0},
		{name: "one element", data: []int{7}, want: 7},
		{name: "maximum at beginning", data: []int{9, 2, 3}, want: 9},
		{name: "maximum in middle", data: []int{1, 10, 3}, want: 10},
		{name: "maximum at end", data: []int{1, 2, 11}, want: 11},
		{name: "all equal", data: []int{4, 4, 4}, want: 4},
		{name: "negative values", data: []int{-8, -2, -5}, want: -2},
		{name: "mixed values", data: []int{-3, 0, 12, 5}, want: 12},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := maximum(test.data); got != test.want {
				t.Errorf("maximum(%v) = %d, want %d", test.data, got, test.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{name: "nil slice", data: nil, want: 0},
		{name: "empty slice", data: []int{}, want: 0},
		{name: "one element", data: []int{7}, want: 7},
		{name: "fewer elements than chunks", data: []int{2, 9, 4}, want: 9},
		{name: "evenly divisible length", data: []int{1, 8, 3, 5, 2, 7, 4, 6}, want: 8},
		{name: "length with remainder", data: []int{1, 8, 3, 5, 2, 7, 4, 6, 12, 0, 10}, want: 12},
		{name: "maximum in last chunk", data: []int{1, 2, 3, 4, 5, 6, 7, 8, 100}, want: 100},
		{name: "negative values", data: []int{-8, -2, -5}, want: -2},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := maxChunks(test.data); got != test.want {
				t.Errorf("maxChunks(%v) = %d, want %d", test.data, got, test.want)
			}
		})
	}
}

func TestMaximumAndMaxChunksAgree(t *testing.T) {
	data := generateRandomElements(10_003)

	got := []int{maximum(data), maxChunks(data)}
	want := []int{got[0], got[0]}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("maximum and maxChunks returned different results: %v", got)
	}
}

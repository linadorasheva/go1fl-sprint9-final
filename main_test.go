package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	t.Run("empty slice", func(t *testing.T) {
		data := generateRandomElements(0)
		if len(data) != 0 {
			t.Fatalf("expected empty slice, got len=%d", len(data))
		}
	})

	t.Run("negative size", func(t *testing.T) {
		data := generateRandomElements(-5)
		if len(data) != 0 {
			t.Fatalf("expected empty slice, got len=%d", len(data))
		}
	})

	t.Run("positive numbers", func(t *testing.T) {
		const size = 100
		data := generateRandomElements(size)
		if len(data) != size {
			t.Fatalf("expected len=%d, got len=%d", size, len(data))
		}

		for i, value := range data {
			if value <= 0 {
				t.Fatalf("expected positive number at index %d, got %d", i, value)
			}
		}
	})
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{
			name: "empty slice",
			data: []int{},
			want: 0,
		},
		{
			name: "single element",
			data: []int{42},
			want: 42,
		},
		{
			name: "multiple elements",
			data: []int{1, 5, 3, 9, 2},
			want: 9,
		},
		{
			name: "max at the beginning",
			data: []int{10, 2, 3},
			want: 10,
		},
		{
			name: "max at the end",
			data: []int{2, 3, 10},
			want: 10,
		},
		{
			name: "equal elements",
			data: []int{7, 7, 7},
			want: 7,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maximum(tt.data)
			if got != tt.want {
				t.Fatalf("maximum() = %d, want %d", got, tt.want)
			}
		})
	}
}

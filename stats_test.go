package main

import (
	"errors"
	"testing"
)

func TestSum(t *testing.T) {
	cases := []struct {
		name string
		in   []float64
		want float64
	}{
		{"empty", nil, 0},
		{"single", []float64{4}, 4},
		{"several", []float64{1, 2, 3.5}, 6.5},
		{"negatives", []float64{-2, 2, -5}, -5},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Sum(c.in); got != c.want {
				t.Errorf("Sum(%v) = %g, want %g", c.in, got, c.want)
			}
		})
	}
}

func TestMean(t *testing.T) {
	cases := []struct {
		name    string
		in      []float64
		want    float64
		wantErr bool
	}{
		{"empty is error", nil, 0, true},
		{"single", []float64{7}, 7, false},
		{"average", []float64{2, 4, 6}, 4, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := Mean(c.in)
			if c.wantErr {
				if !errors.Is(err, ErrNoData) {
					t.Fatalf("Mean(%v) error = %v, want ErrNoData", c.in, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Mean(%v) unexpected error: %v", c.in, err)
			}
			if got != c.want {
				t.Errorf("Mean(%v) = %g, want %g", c.in, got, c.want)
			}
		})
	}
}

func TestMax(t *testing.T) {
	cases := []struct {
		name    string
		in      []float64
		want    float64
		wantErr bool
	}{
		{"empty is error", nil, 0, true},
		{"single", []float64{9}, 9, false},
		{"last largest", []float64{1, 5, 9}, 9, false},
		{"first largest", []float64{9, 5, 1}, 9, false},
		{"negatives", []float64{-9, -5, -1}, -1, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := Max(c.in)
			if c.wantErr {
				if !errors.Is(err, ErrNoData) {
					t.Fatalf("Max(%v) error = %v, want ErrNoData", c.in, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Max(%v) unexpected error: %v", c.in, err)
			}
			if got != c.want {
				t.Errorf("Max(%v) = %g, want %g", c.in, got, c.want)
			}
		})
	}
}

func TestRun(t *testing.T) {
	if err := run([]string{"1", "2", "3"}); err != nil {
		t.Errorf("run with valid numbers returned error: %v", err)
	}
	if err := run(nil); err == nil {
		t.Error("run with no args should return an error")
	}
	if err := run([]string{"1", "banana"}); err == nil {
		t.Error("run with a non-number should return an error")
	}
}

package aoc2026

import "testing"

func TestDay2Part1(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		in   []string
		want int
	}{
		"Example 1": {
			in: []string{
				"obbvb",
			},
			want: 16,
		},
		"Example 2": {
			in: []string{
				"roygbv",
			},
			want: 11,
		},
		"Example 3": {
			in: []string{
				"vbgyor",
			},
			want: 30,
		},
		"Example 4": {
			in: []string{
				"vvvvvv",
			},
			want: 35,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := day2Part1(tt.in)

			if err != nil {
				t.Fatalf("day2Part1(%s) error = %v but no error expected", tt.in, err)
			}

			if got != tt.want {
				t.Errorf("day2Part1(%s) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

func TestDay2Part2(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		in   []string
		want int
	}{
		"Example 1": {
			in: []string{
				"rybryb",
			},
			want: 32,
		},
		"Example 2": {
			in: []string{
				"vrvbvg",
			},
			want: 33,
		},
		"Example 3": {
			in: []string{
				"groovyyoyo",
			},
			want: 55,
		},
		"Example 4": {
			in: []string{
				"roygbvroygbvroygbv",
			},
			want: 103,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := day2Part2(tt.in)

			if err != nil {
				t.Fatalf("day2Part2(%s) error = %v but no error expected", tt.in, err)
			}

			if got != tt.want {
				t.Errorf("day2Part2(%s) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

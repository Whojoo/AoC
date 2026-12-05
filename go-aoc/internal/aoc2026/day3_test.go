package aoc2026

import "testing"

func TestDay3Part1(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		in   []string
		want int
	}{
		"Single square 1": {
			in: []string{
				"#...#",
				".....",
				".....",
				".....",
				"#...#",
			},
			want: 1,
		},
		"Single square 2": {
			in: []string{
				".#..#",
				".....",
				".....",
				".#..#",
				".....",
			},
			want: 1,
		},
		"Single square 3": {
			in: []string{
				".....",
				".....",
				".##..",
				".##..",
				".....",
			},
			want: 1,
		},
		"Single square 4": {
			in: []string{
				"#.###",
				".##.#",
				"##.##",
				".#.#.",
				".##.#",
			},
			want: 1,
		},
		"Two squares 1": {
			in: []string{
				"#..#",
				".##.",
				".##.",
				"#..#",
			},
			want: 2,
		},
		"Two squares 2": {
			in: []string{
				"#...#",
				".....",
				"..#.#",
				".....",
				"#.#.#",
			},
			want: 2,
		},
		"Two squares 3": {
			in: []string{
				"#...#..",
				".......",
				"..#...#",
				".......",
				"#...#..",
				".......",
				"..#...#",
			},
			want: 2,
		},
		"Two squares 4": {
			in: []string{
				".##..",
				".##.#",
				".....",
				"#.##.",
				"..##.",
			},
			want: 2,
		},
		"Five squares 1": {
			in: []string{
				"#.#.#",
				".....",
				"#.#.#",
				".....",
				"#.#.#",
			},
			want: 5,
		},
		"Thirty squares 1": {
			in: []string{
				"#####",
				"#####",
				"#####",
				"#####",
				"#####",
			},
			want: 30,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := day3Part1(tt.in)

			if err != nil {
				t.Fatalf("day3Part1(%s) error = %v but no error expected", tt.in, err)
			}

			if got != tt.want {
				t.Errorf("day3Part1(%s) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

func TestDay3Part2(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		in   []string
		want int
	}{
		"Single square 1": {
			in: []string{
				"#...#",
				".....",
				".....",
				".....",
				"#...#",
			},
			want: 1,
		},
		"Single square 2": {
			in: []string{
				".#...",
				"....#",
				".....",
				"#....",
				"...#.",
			},
			want: 1,
		},
		"Single square 3": {
			in: []string{
				"..#..",
				".....",
				"#...#",
				".....",
				"..#..",
			},
			want: 1,
		},
		"Single square 4": {
			in: []string{
				"....#..",
				".......",
				"#......",
				".......",
				"......#",
				".......",
				"..#....",
			},
			want: 1,
		},
		"Six squares 1": {
			in: []string{
				"#..#..#",
				".......",
				".......",
				"#..#..#",
				".......",
				".......",
				"#..#..#",
			},
			want: 6,
		},
		"Six squares 2": {
			in: []string{
				"..#....",
				"....#..",
				".#....#",
				"...#...",
				"#....#.",
				"..#....",
				"....#..",
			},
			want: 6,
		},
		"Five squares 1": {
			in: []string{
				"#.###",
				".##.#",
				"##.##",
				".#.#.",
				".##.#",
			},
			want: 5,
		},
		"Many squares 1": {
			in: []string{
				"#######",
				"#######",
				"#######",
				"#######",
				"#######",
				"#######",
				"#######",
			},
			want: 196,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := day3Part2(tt.in)

			if err != nil {
				t.Fatalf("day3Part2(%s) error = %v but no error expected", tt.in, err)
			}

			if got != tt.want {
				t.Errorf("day3Part2(%s) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

package aoc2026

import "testing"

func TestDay1Part1(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		in   []string
		want int
	}{
		"Example 1": {
			in: []string{
				"57",
				"55",
				"76",
				"57",
				"57",
				"78",
				"57",
				"45",
				"43",
				"78",
				"43",
				"76",
				"43",
				"78",
				"57",
				"45",
				"57",
				"76",
				"43",
				"43",
				"76",
			},
			want: 186276,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := day1Part1(tt.in)

			if err != nil {
				t.Fatalf("day1Part1(%s) error = %v but no error expected", tt.in, err)
			}

			if got != tt.want {
				t.Errorf("day1Part1(%s) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

func TestDay1Part1Sorting(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		in   []string
		want int
	}{
		"Example 1": {
			in: []string{
				"57",
				"55",
				"76",
				"57",
				"57",
				"78",
				"57",
				"45",
				"43",
				"78",
				"43",
				"76",
				"43",
				"78",
				"57",
				"45",
				"57",
				"76",
				"43",
				"43",
				"76",
			},
			want: 186276,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := day1Part1Sorting(tt.in)

			if err != nil {
				t.Fatalf("day1Part1Sorting(%s) error = %v but no error expected", tt.in, err)
			}

			if got != tt.want {
				t.Errorf("day1Part1Sorting(%s) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

func TestDay1Part2(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		in   []string
		want int
	}{
		"Example 1": {
			in: []string{
				"57",
				"55",
				"76",
				"57",
				"57",
				"78",
				"57",
				"45",
				"43",
				"78",
				"43",
				"76",
				"43",
				"78",
				"57",
				"45",
				"57",
				"76",
				"43",
				"43",
				"76",
			},
			want: 193050,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := day1Part2(tt.in)

			if err != nil {
				t.Fatalf("day1Part2(%s) error = %v but no error expected", tt.in, err)
			}

			if got != tt.want {
				t.Errorf("day1Part2(%s) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

func BenchmarkDay1Part1(b *testing.B) {
	in := []string{
		"57",
		"55",
		"76",
		"57",
		"57",
		"78",
		"57",
		"45",
		"43",
		"78",
		"43",
		"76",
		"43",
		"78",
		"57",
		"45",
		"57",
		"76",
		"43",
		"43",
		"76",
	}
	b.ReportAllocs()

	for b.Loop() {
		_, _ = day1Part1(in)
	}
}

func BenchmarkDay1Part1Sorting(b *testing.B) {
	in := []string{
		"57",
		"55",
		"76",
		"57",
		"57",
		"78",
		"57",
		"45",
		"43",
		"78",
		"43",
		"76",
		"43",
		"78",
		"57",
		"45",
		"57",
		"76",
		"43",
		"43",
		"76",
	}
	b.ReportAllocs()

	for b.Loop() {
		_, _ = day1Part1Sorting(in)
	}
}

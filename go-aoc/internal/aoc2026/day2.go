package aoc2026

import (
	"cmp"
	"errors"
	"slices"
)

const day2MaxLength = 6

func Day2(in []string) (int, int, error) {
	var p1, p2 int
	var err error

	if p1, err = day2Part1(in); err != nil {
		return 0, 0, err
	}

	if p2, err = day2Part2(in); err != nil {
		return 0, 0, err
	}

	return p1, p2, nil
}

func day2Part1(in []string) (int, error) {
	// Input should not exceed the length of 1
	if len(in) > 1 {
		return 0, errors.New("input should be a single line")
	}

	// Always roygbv, start at r
	line := in[0]
	distance := 0

	for _, l := range line {
		// Check position of character (r=0, o=1, y=2, g=3, b=4, v=5)
		currentPos := distance % day2MaxLength
		pos := getCharacterPos(l)

		// If equal => +6
		// If ahead => + (pos-currentPos)
		// If behind => + 6 - (currentPost-pos)

		if currentPos == pos {
			distance = distance + day2MaxLength
		} else if currentPos > pos {
			distance = distance + day2MaxLength - (currentPos - pos)
		} else {
			distance = distance + (pos - currentPos)
		}
	}

	return distance, nil
}

func day2Part2(in []string) (int, error) {
	// Input should not exceed the length of 1
	if len(in) > 1 {
		return 0, errors.New("input should be a single line")
	}

	occurrenceMap := map[int32]int{
		'r': 0,
		'o': 0,
		'y': 0,
		'g': 0,
		'b': 0,
		'v': 0,
	}

	for _, c := range in[0] {
		occurrenceMap[c] = occurrenceMap[c] + 1
	}

	const maxLength = 6
	current := 'r'
	distance := 0

	// Look for longest travel and continue
	for {
		if occurrenceMap[current] > 0 {
			distance = distance + occurrenceMap[current]*maxLength
			occurrenceMap[current] = 0
		}

		// Find next farthest away
		whereDistance := make([]int32, 0, maxLength)
		for k, v := range occurrenceMap {
			if v > 0 {
				whereDistance = append(whereDistance, k)
			}
		}

		// None with occurrences so leave
		if len(whereDistance) == 0 {
			break
		}

		selectDistance := make([]struct {
			char int32
			dist int
		}, 0, len(whereDistance))
		for _, c := range whereDistance {
			selectDistance = append(selectDistance, struct {
				char int32
				dist int
			}{c, distanceFrom(current, c)})
		}

		slices.SortFunc(selectDistance, func(a, b struct {
			char int32
			dist int
		}) int {
			return cmp.Compare(b.dist, a.dist)
		})

		current = selectDistance[0].char
		distance = distance + selectDistance[0].dist
		occurrenceMap[current] = occurrenceMap[current] - 1
	}

	return distance, nil
}

func distanceFrom(from, to int32) int {
	f, t := getCharacterPos(from), getCharacterPos(to)
	if f == t {
		return day2MaxLength
	} else if f > t {
		return day2MaxLength - (f - t)
	}

	return t - f
}

func getCharacterPos(c int32) int {
	switch c {
	case 'o':
		return 1
	case 'y':
		return 2
	case 'g':
		return 3
	case 'b':
		return 4
	case 'v':
		return 5
	default:
		return 0
	}
}

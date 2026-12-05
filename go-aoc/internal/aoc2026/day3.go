package aoc2026

import (
	"errors"
	"fmt"
	"iter"
)

func Day3(in []string) (int, int, error) {
	var p1, p2 int
	var err error

	if p1, err = day3Part1(in); err != nil {
		return 0, 0, err
	}

	if p2, err = day3Part2(in); err != nil {
		return 0, 0, err
	}

	return p1, p2, nil
}

func day3Part1(in []string) (int, error) {
	const tree int32 = '#'
	const treeUint = uint8(tree)
	squares := 0

	// 1. Create a world map with coordinates
	// Or just use the input as world
	for i, l := range in {
		// 5. Repeat until we checked everything except the last column and last row
		if i == (len(in) - 1) {
			break
		}

		for j, c := range l {
			// 2. Find first #, only look further and find next #
			// 5. Repeat until we checked everything except the last column and last row
			if c != tree || j == (len(l)-1) {
				continue
			}

			// 3. Find each next # for possible squares
			for n := j + 1; n < len(l); n++ {
				// Check if looking ahead is still useful
				dist := n - j
				if dist >= len(l) || (i+dist) >= len(in) {
					break
				}

				if l[n] != treeUint {
					continue
				}

				// 4. For each found #, check if there are 2 below in a square formation
				if (in[i+dist][j] == treeUint) && (in[i+dist][j+dist] == treeUint) {
					squares++
				}
			}
		}
	}

	return squares, nil
}

func day3Part2(in []string) (int, error) {
	const tree int32 = '#'
	squares := 0

	world := make([][]int32, len(in))
	for i, l := range in {
		world[i] = make([]int32, len(in[i]))
		for j, c := range l {
			world[i][j] = c
		}
	}

	for i := range world {
		for j, c := range world[i] {
			if c != tree {
				continue
			}

			for s2 := range day3FindTreesForSquares(world, i, j) {
				hasSquare, err := day3HasSquare(world, i, j, s2.i, s2.j)
				if err != nil {
					return 0, err
				}

				if hasSquare {
					squares++
				}
			}
		}
	}

	return squares, nil
}

func day3HasSquare(world [][]int32, i1, j1, i2, j2 int) (bool, error) {
	if i2 < i1 {
		return false, errors.New(fmt.Sprintf("i2 < i1 failed. (j1=%d, i1=%d) (j2=%d, i2=%d)", j1, i1, j2, i2))
	}
	if j2 <= j1 {
		return false, errors.New(fmt.Sprintf("j2 <= j1 failed. (j1=%d, i1=%d) (j2=%d, i2=%d)", j1, i1, j2, i2))
	}

	horizontal, vertical := j2-j1, i2-i1

	/**
	.1.... _ .1...2
	.....2 _ ......
	...... _ ......
	...... _ ......
	4..... _ .4...3
	....3. _ ......
	1=(j1,i1)
	2=(j2,i2)

	horizontal = 4
	vertical = 1 (0 in second)
	1->2 = j+horizontal, i+vertical
	2->3 = j-vertical, i+horizontal
	3->4 = j-horizontal, i-vertical
	*/

	i3, j3 := i2+horizontal, j2-vertical
	i4, j4 := i3-vertical, j3-horizontal

	b3 := i3 >= 0 && i3 < len(world) && j3 >= 0 && j3 < len(world[i3])
	b4 := i4 >= 0 && i4 < len(world) && j4 >= 0 && j4 < len(world[i4])

	return b3 && b4, nil
}

func day3FindTreesForSquares(world [][]int32, i, j int) iter.Seq[struct{ i, j int }] {
	return func(yield func(struct{ i, j int }) bool) {
		for i2 := i; i2 < len(world); i2++ {
			for j2 := j + 1; j2 < len(world[i2]); j2++ {
				if j2 != '#' {
					continue
				}

				if !yield(struct{ i, j int }{i2, j2}) {
					return
				}
			}
		}
	}
}

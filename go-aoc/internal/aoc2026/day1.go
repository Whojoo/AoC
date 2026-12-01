package aoc2026

import (
	"cmp"
	"slices"
	"strconv"
)

func Day1(in []string) (int, int, error) {
	var p1, p2 int
	var err error

	if p1, err = day1Part1(in); err != nil {
		return 0, 0, err
	}

	if p2, err = day1Part2(in); err != nil {
		return 0, 0, err
	}

	return p1, p2, nil
}

func day1Part1(in []string) (int, error) {
	counter := make(map[int]int)
	var t1, t2, t3 int

	for _, s := range in {
		id, err := strconv.Atoi(s)
		if err != nil {
			return 0, err
		}

		if _, ok := counter[id]; !ok {
			counter[id] = 0
		}

		counter[id] = counter[id] + 1

		// Pre-fill 1, 2 and 3. They are confirmed 3 different values in my personal input (and in the test)
		if t1 == 0 || t2 == 0 || t3 == 0 {
			if t3 == 0 {
				t3 = id
				continue
			}

			if t2 == 0 {
				t2 = id
				continue
			}

			t1 = id
			continue
		}

		// if id == 1 => do nothing
		// if id == 2 => check if 1 and 2 need to be swapped
		// if id == 3 => check if 2 and 3 need to be swapped => check if 1 and 2 need to be swapped (the 2 could be equal)
		// else check if 3 and id need to be swapped => 2 and 3 => 1 and 2
		// So start from the back and do all 4
		if id != t3 && id != t2 && id != t1 && counter[id] > counter[t3] {
			t3 = id
		}

		if id == t3 && counter[t3] > counter[t2] {
			t2, t3 = t3, t2
		}

		if id == t2 && counter[t2] > counter[t1] {
			t1, t2 = t2, t1
		}
	}

	return t1 * t2 * t3, nil
}

func day1Part1Sorting(in []string) (int, error) {
	list, err := retrieveSortedSlice(in, false)
	if err != nil {
		return 0, err
	}

	return list[0].Id * list[1].Id * list[2].Id, nil
}

func day1Part2(in []string) (int, error) {
	list, err := retrieveSortedSlice(in, true)
	if err != nil {
		return 0, err
	}

	return list[0].Id * list[1].Id * list[2].Id, nil
}

func retrieveSortedSlice(in []string, asc bool) ([]day1Counter, error) {
	counter := make(map[int]int)

	for _, s := range in {
		id, err := strconv.Atoi(s)
		if err != nil {
			return nil, err
		}

		if _, ok := counter[id]; !ok {
			counter[id] = 0
		}

		counter[id] = counter[id] + 1
	}

	list := make([]day1Counter, 0, len(counter))

	for k, v := range counter {
		list = append(list, day1Counter{Id: k, Count: v})
	}

	slices.SortFunc(list, func(a, b day1Counter) int {
		if asc {
			return cmp.Compare(a.Count, b.Count)
		}
		return cmp.Compare(b.Count, a.Count)
	})

	return list, nil
}

type day1Counter struct {
	Id, Count int
}

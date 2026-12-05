package io

import (
	"bufio"
	"fmt"
	"os"
)

func ReadFromCli() ([]string, error) {
	scanner := bufio.NewScanner(os.Stdin)
	lines := make([]string, 0)

	fmt.Printf("Provide input and finish with an empty line:\n")

	for scanner.Scan() {
		i := scanner.Text()
		if i == "" {
			break
		}

		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return lines, nil
}

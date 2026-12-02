package main

import (
	"bufio"
	"fmt"
	"os"
)

func readFile(path string) string {
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	var line string
	for scanner.Scan() {
		line = scanner.Text()
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return line
}

func main() {
	program := readFile("input.txt")
	idxes := map[rune]int{'r': 1, 'o': 2, 'y': 3, 'g': 4, 'b': 5, 'v': 6}

	steps, cur := 0, 'r'
	for _, r := range program {
		if r == cur {
			steps += len(idxes)
		} else if idxes[r] > idxes[cur] {
			steps += idxes[r] - idxes[cur]
			cur = r
		} else {
			steps += len(idxes) - idxes[cur] + idxes[r]
			cur = r
		}
	}
	fmt.Println(steps)
}

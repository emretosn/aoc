package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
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

func countSteps(program string, idxes map[rune]int) int {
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
	return steps
}

func orderedProgram(program string, longOrder []rune) string {
	pCMap := make(map[rune]int)
	for _, r := range program {
		pCMap[r]++
	}
	var sb strings.Builder
	for _, r := range longOrder {
		sb.WriteString(strings.Repeat(string(r), pCMap[r]))
	}
	return sb.String()
}

func main() {
	program := readFile("input.txt")
	idxes := map[rune]int{'r': 1, 'o': 2, 'y': 3, 'g': 4, 'b': 5, 'v': 6}
	longOrder := []rune{'r', 'v', 'b', 'g', 'y', 'o'}

	oProgram := orderedProgram(program, longOrder)

	fmt.Println(countSteps(program, idxes))
	fmt.Println(countSteps(oProgram, idxes))
}

package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
)

type pair struct {
	num 	int
	count 	int
}

func readFile(path string) map[int]int {
	f, _ := os.Open(path)
	defer f.Close()

	nums := make(map[int]int)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		num, _ := strconv.Atoi(line)
		nums[num]++
	}
	return nums
}

func mulThree(nums map[int]int, comp func(a, b int) bool, start int) int {
	three := [3]pair{{0,start},{0,start},{0,start}}
	for n, c := range nums {
		p := pair{n, c}
		if comp(c, three[0].count) {
			three[0], three[1], three[2] = p, three[0], three[1]
		} else if comp(c, three[1].count) {
			three[1], three[2] = p, three[1]
		} else if comp(c, three[2].count) {
			three[2] = p
		}
	}
	return three[0].num * three[1].num * three[2].num
}

func main() {
	nums := readFile("input.txt")
	fmt.Println(mulThree(nums, func(a, b int) bool { return a > b }, 0))
	fmt.Println(mulThree(nums, func(a, b int) bool { return a < b}, math.MaxInt))
}

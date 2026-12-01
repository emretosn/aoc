package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

type pair struct {
	num 	int
	count 	int
}

func main() {
	f, _ := os.Open("input.txt")
	defer f.Close()

	nums := make(map[int]int)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		num, _ := strconv.Atoi(line)
		nums[num]++
	}

	var top [3]pair
	for n, c := range nums {
		p := pair{n, c}
		if c > top[0].count {
			top[0], top[1], top[2] = p, top[0], top[1]
		} else if c > top[1].count {
			top[1], top[2] = p, top[1]
		} else if c > top[2].count {
			top[2] = p
		}
	}
	fmt.Println(top[0].num*top[1].num*top[2].num)
}

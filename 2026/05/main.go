package main

import "fmt"

func pushNum(display, num int) int {
	return display * 10 + num
}

func mulNum(display, num int) int {
	return display * num
}

func divNum(display, num int) int {
	return display / num
}

func changeNum(display, from, to int) int {
	front := display / 10
	last := display % 10
	if last == from { last = to }
	if front == 0 {
		return last
	}
	change := changeNum(front, from, to)
	return change * 10 + last
}

func octNum(display int) int {
	div, pos, ret := display, 1, 0
	for div != 0 {
		ret += pos * (div % 8)
		pos *= 10
		div /= 8
	}
	return ret
}

func bkspNum(display int) int {
	return display / 10
}

func main() {
	buttons := []func(int) int {
		func(x int) int { return mulNum(x, 9) },
		func(x int) int { return changeNum(x, 0, 5) },
		func(x int) int { return changeNum(x, 1, 9) },
		func(x int) int { return mulNum(x, 6) },
		func(x int) int { return pushNum(x, 9) },
		func(x int) int { return divNum(x, 2) },
		func(x int) int { return pushNum(x, 6) },
		func(x int) int { return octNum(x) },
		func(x int) int { return bkspNum(x) },
	}

	reachable := make(map[int]struct{})
	display := 0
	for _, bOne := range buttons {
		displayOne := bOne(display)
		reachable[displayOne] = struct{}{}
		for _, bTwo := range buttons {
			displayTwo := bTwo(displayOne)
			reachable[displayTwo] = struct{}{}
			for _, bThree := range buttons {
				displayThree := bThree(displayTwo)
				reachable[displayThree] = struct{}{}
			}
		}
		display = 0
	}

	ret := 0
	for k := range reachable {
		ret += k
	}
	fmt.Println(ret)
}

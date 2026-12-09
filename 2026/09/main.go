package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"
)

func readFile(path string) [][]rune {
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	var runes [][]rune
	for scanner.Scan() {
		runes = append(runes, []rune(scanner.Text()))
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
	return runes
}

type grid [][]rune

func (g grid) up(i, j int) bool { return i > 0 && strings.ContainsRune("|F7", g[i-1][j]) }

func (g grid) blockedUp(i, j int) bool { return i == 0 || !strings.ContainsRune(".|F7", g[i-1][j]) }

func (g grid) down(i, j int) bool { return i < len(g)-1 && strings.ContainsRune("|LJ", g[i+1][j]) }

func (g grid) blockedDown(i, j int) bool { return i == len(g)-1 || !strings.ContainsRune(".|LJ", g[i+1][j]) }

func (g grid) left(i, j int) bool { return j > 0 && strings.ContainsRune("-FL", g[i][j-1]) }

func (g grid) blockedLeft(i, j int) bool { return j == 0 || !strings.ContainsRune(".-FL", g[i][j-1]) }

func (g grid) right(i, j int) bool { return j < len(g[i])-1 && strings.ContainsRune("-7J", g[i][j+1]) }

func (g grid) blockedRight(i, j int) bool { return j == len(g[i])-1 || !strings.ContainsRune(".-7J", g[i][j+1]) }

func (g grid) evaluatePoint(i, j int, noLoops bool) []rune {
	var ret []rune
	if !g.blockedUp(i, j) && !g.blockedDown(i,j) && !g.left(i,j) && !g.right(i,j) { ret = append(ret, '|') }
	if !g.blockedLeft(i,j) && !g.blockedRight(i,j) && !g.up(i, j) && !g.down(i,j) { ret = append(ret, '-') }
	if !g.blockedRight(i, j) && !g.blockedDown(i,j) && !g.up(i,j) && !g.left(i,j) { ret = append(ret, 'F') }
	if !g.blockedLeft(i, j) && !g.blockedDown(i,j) && !g.up(i,j) && !g.right(i,j) { ret = append(ret, '7') }
	if !g.blockedUp(i, j) && !g.blockedRight(i,j) && !g.left(i,j) && !g.down(i,j) { ret = append(ret, 'L') }
	if !g.blockedUp(i, j) && !g.blockedLeft(i,j) && !g.down(i,j) && !g.right(i,j) { ret = append(ret, 'J') }
	if noLoops { ret = slices.DeleteFunc(ret, func(r rune) bool { return g.closesEarlyLoop(i, j, r) }) }
	return ret
}

func (g grid) certainNext(ci, cj, pi, pj int) (int, int, bool) {
	candidates := []rune{g[ci][cj]}
	if g[ci][cj] == '.' { candidates = g.evaluatePoint(ci, cj, false) }
	for _, d := range dirs[candidates[0]] {
		ni, nj := ci+d[0], cj+d[1]
		if ni == pi && nj == pj { continue }
		if !slices.ContainsFunc(candidates, func(c rune) bool { return dirs[c][0] != d && dirs[c][1] != d }) { return ni, nj, true }
	}
	return 0, 0, false
}

func (g grid) closesEarlyLoop(i, j int, r rune) bool {
	d := dirs[r]
	ai, aj, bi, bj := i+d[0][0], j+d[0][1], i+d[1][0], j+d[1][1]
	pi, pj, ci, cj := i, j, ai, aj
	for n := 2; ; n++ {
		if (ci == bi && cj == bj) || (ci == i && cj == j) { return n < g.openCells() }
		ni, nj, ok := g.certainNext(ci, cj, pi, pj)
		if !ok { return false }
		pi, pj, ci, cj = ci, cj, ni, nj
	}
}

func (g grid) openCells() int {
	n := 0
	for _, t := range g {
		for _, r := range t {
			if r != '#' { n++ }
		}
	}
	return n
}

func (g grid) fillTraces(noLoops bool) bool {
	for changed := true; changed; {
		changed = false
		for i, t := range g {
			for j, r := range t {
				if r != '.' { continue }
				candidates := g.evaluatePoint(i, j, noLoops)
				if len(candidates) == 0 { return false }
				if len(candidates) == 1 { t[j] = candidates[0]; changed = true }
			}
		}
	}
	return true
}

func (g grid) solveGrid() (grid, bool) {
	gCopy := make(grid, len(g))
	for i := range g { gCopy[i] = slices.Clone(g[i]) }

	if !gCopy.fillTraces(true) {
		return nil, false
	}

	di, dj := -1, -1
	find:
	for i, gc := range gCopy {
		for j, r := range gc {
			if r == '.' { di, dj = i, j; break find }
		}
	}

	if di < 0 { return gCopy, gCopy.isSingleLoop() }

	for _, s := range gCopy.evaluatePoint(di, dj, true) {
		gCopy[di][dj] = s
		if solved, ok := gCopy.solveGrid(); ok {
			return solved, true
		}
	}

	return nil, false
}

var dirs = map[rune][2][2]int{
	'|': {{-1, 0}, {1, 0}},
	'-': {{0, -1}, {0, 1}},
	'F': {{0, 1}, {1, 0}},
	'7': {{0, -1}, {1, 0}},
	'L': {{-1, 0}, {0, 1}},
	'J': {{-1, 0}, {0, -1}},
}

func (g grid) isSingleLoop() bool {
	total, si, sj := 0, -1, -1
	for i, t := range g {
		for j, r := range t {
			if r != '#' {
				total++
				if si < 0 { si, sj = i, j }
			}
		}
	}
	if total == 0 { return false }

	pi, pj, ci, cj := -1, -1, si, sj
	for n := 1; ; n++ {
		d := dirs[g[ci][cj]]
		ni, nj := ci+d[0][0], cj+d[0][1]
		if ni == pi && nj == pj { ni, nj = ci+d[1][0], cj+d[1][1] }
		pi, pj, ci, cj = ci, cj, ni, nj
		if ci == si && cj == sj { return n == total }
		if n > total { return false }
	}
}

var traceTimes = map[rune]int{
	'|': 2,
	'-': 3,
	'F': 5,
	'7': 7,
	'L': 11,
	'J': 13,
}

func (g grid) printTime() int {
	time := 0
	for i, t := range g {
		for j, r := range t {
			if !strings.ContainsRune("#.", r) {
				time += traceTimes[r] * (1 + i + (1000*j))
			}
		}
	}
	return time
}

func main() {
	traces := readFile("input.txt")
	g := grid(traces)

	g.fillTraces(false)
	fmt.Println(g.printTime())

	solved, _ := g.solveGrid()
	fmt.Println(solved.printTime())
}

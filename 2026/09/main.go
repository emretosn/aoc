package main

import (
	"bufio"
	"fmt"
	"os"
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
	for i := 0; scanner.Scan(); i++ {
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

func (g grid) fillTraces() {
	for changed := true; changed; {
		changed = false
		for i, t := range g {
			for j, r := range t {
				if r != '.' { continue }
				cnt := 0
				var candidate rune
				if !g.blockedUp(i, j) && !g.blockedDown(i,j) && !g.left(i,j) && !g.right(i,j) { cnt++; candidate = '|' }
				if !g.blockedLeft(i,j) && !g.blockedRight(i,j) && !g.up(i, j) && !g.down(i,j) { cnt++; candidate = '-' }
				if !g.blockedRight(i, j) && !g.blockedDown(i,j) && !g.up(i,j) && !g.left(i,j) { cnt++; candidate = 'F' }
				if !g.blockedLeft(i, j) && !g.blockedDown(i,j) && !g.up(i,j) && !g.right(i,j) { cnt++; candidate = '7' }
				if !g.blockedUp(i, j) && !g.blockedRight(i,j) && !g.left(i,j) && !g.down(i,j) { cnt++; candidate = 'L' }
				if !g.blockedUp(i, j) && !g.blockedLeft(i,j) && !g.down(i,j) && !g.right(i,j) { cnt++; candidate = 'J' }
				if cnt == 1 { t[j] = candidate; changed = true }
			}
		}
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
	g.fillTraces()
	fmt.Println(g.printTime())
}

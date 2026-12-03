package main

import (
	"bufio"
	"fmt"
	"os"
)


func readFile(path string) []string {
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	var line string
	var lines []string
	for scanner.Scan() {
		line = scanner.Text()
		lines = append(lines, line)
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
	return lines
}

type pos struct {
	row int
	col int
}

func posMap(lines []string) map[pos]struct{} {
	pMap := make(map[pos]struct{})
	for i, l := range lines {
		for j, r := range l {
			if r == 35 {
				pMap[pos{i,j}] = struct{}{}
			}
		}
	}
	return pMap
}

func checkSquare(lines []string, pMap map[pos]struct{}) int {
	ret := 0
	for i, l := range lines {
		for j, r := range l {
			if r == 35 {
				for k, c := range l[j+1:] {
					if c == 35 {
						_, oklb := pMap[pos{i+k+1, j}]
						_, okrb := pMap[pos{i+k+1, j+k+1}]
						if oklb && okrb {
							ret++
						}
					}
				}
			}
		}
	}
	return ret
}


func main() {
	lines := readFile("input.txt")
	pMap := posMap(lines)
	fmt.Println(checkSquare(lines, pMap))
}

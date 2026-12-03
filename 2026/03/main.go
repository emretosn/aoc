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

func positions(lines []string) (map[pos]struct{}, []pos) {
	pMap := make(map[pos]struct{})
	var pSlice []pos
	for i, l := range lines {
		for j, r := range l {
			if r == 35 {
				pMap[pos{i,j}] = struct{}{}
				pSlice = append(pSlice, pos{i,j})
			}
		}
	}
	return pMap, pSlice
}

func checkSquares(lines []string, pMap map[pos]struct{}) int {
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

func checkRotSquares(pSlice []pos, pMap map[pos]struct{}) int {
	ret := 0
	for i, sOne := range pSlice {
		for _, sTwo := range pSlice[i+1:] {
			distX := sOne.row - sTwo.row
			distY := sOne.col - sTwo.col
			_, oklb := pMap[pos{sOne.row+distY, sOne.col-distX}]
			_, okrb := pMap[pos{sTwo.row+distY, sTwo.col-distX}]
			_, oklbneg := pMap[pos{sOne.row-distY, sOne.col+distX}]
			_, okrbneg := pMap[pos{sTwo.row-distY, sTwo.col+distX}]
			if oklb && okrb {
				ret++
			}
			if oklbneg && okrbneg {
				ret++
			}

		}
	}
	return ret/4
}


func main() {
	lines := readFile("input.txt")
	pMap, pSlice := positions(lines)
	fmt.Println(checkSquares(lines, pMap))
	fmt.Println(checkRotSquares(pSlice, pMap))
}

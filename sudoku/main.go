package main

import (
	"fmt"
	"os"
)

func parseArgs(g *[9][9]byte) int {
	if len(os.Args) != 10 {
		return 0
	}

	for i := 0; i < 9; i++ {
		s := os.Args[i+1]

		if len(s) != 9 {
			return 0
		}

		for j := 0; j < 9; j++ {
			c := s[j]

			if (c < '1' || c > '9') && c != '.' {
				return 0
			}

			g[i][j] = c
		}
	}

	return 1
}

func printGrid(g *[9][9]byte) {
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			fmt.Printf("%c ", g[i][j])

			if j < 8 {
				fmt.Printf(" ")
			}
		}

		fmt.Printf("\n")
	}
}

func main() {

	var grid [9][9]byte

	if parseArgs(&grid) == 0 {
		fmt.Printf("Error")
		return
	}

	if SolveSudoku(&grid) == 0 {
		fmt.Printf("Error")
		return
	}

	printGrid(&grid)
}

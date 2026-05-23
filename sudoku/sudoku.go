package main

func FindEmptyCell(g *[9][9]byte, r *int, c *int) int {

	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			if g[i][j] == '.' {
				*r = i
				*c = j
				return 1
			}
		}
	}

	return 0

}

func IsSafe(g *[9][9]byte, r int, c int, n byte) int {
	for k := 0; k < 9; k++ {
		if g[r][k] == n || g[k][c] == n {
			return 0
		}
	}

	br := (r / 3) * 3
	bc := (c / 3) * 3

	for i := br; i < br+3; i++ {
		for j := bc; j < bc+3; j++ {
			if g[i][j] == n {
				return 0
			}
		}
	}

	return 1
}

func SolveSudoku(g *[9][9]byte) int {
	var r, c int

	if FindEmptyCell(g, &r, &c) == 0 {
		return 1
	}

	for n := byte('1'); n <= byte('9'); n++ {
		if IsSafe(g, r, c, n) == 1 {
			g[r][c] = n

			if SolveSudoku(g) == 1 {
				return 1
			}

			g[r][c] = '.'
		}
	}

	return 0
}

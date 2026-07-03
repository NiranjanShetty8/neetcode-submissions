func isValidSudoku(board [][]byte) bool {
	for i:=0; i<9; i++ {
		rowCheck := make(map[byte]bool)
		colCheck := make(map[byte]bool)
		blockCheck := make(map[byte]bool)
		for j:=0; j<9; j++{
			if board[i][j] != '.'{
				if rowCheck[board[i][j]] {
					return false
				}
				rowCheck[board[i][j]] = true
			}
			if board[j][i] != '.'{
				if colCheck[board[j][i]] {
					return false
				}
				colCheck[board[j][i]] = true
			}
			row := 3 * (i/3) + j/3
			col := 3 * (i%3)+ j%3
			if board[row][col] != '.'{
				if blockCheck[board[row][col]] {
					return false
				}
				blockCheck[board[row][col]] = true
			}
		}
	}	
	return true
}
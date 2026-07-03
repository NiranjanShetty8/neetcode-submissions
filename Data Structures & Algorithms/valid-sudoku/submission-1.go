func isValidSudoku(board [][]byte) bool {
	if !areRowsValid(board) {
		return false
	} 

	if !areColumnsValid(board) {
		return false
	}

	if !areBlocksValid(board) {
		return false
	}

	return true
}

func areRowsValid(board [][]byte) bool {
	for _,rows := range board {
		freq := make(map[byte]uint8)
		for i:=0;i<len(rows);i++ {
			if rows[i] != '.' {
				if freq[rows[i]] != 0 {
					return false
				}
				freq[rows[i]]++
			}
		}
	}
	return true
}

func areColumnsValid(board [][]byte) bool {
	for i:=0;i<=8;i++{
		freq := make(map[byte]uint8)
		for j:=0;j<=8;j++{
			if board[j][i] != '.'{
				if freq[board[j][i]] != 0 {
					return false
				}
				freq[board[j][i]]++
			}
		}
	}
	return true
}

func areBlocksValid(board [][]byte) bool {
	block := 0
	for {
		freq := make(map[byte]uint8)
		for i:=0;i<=2;i++{
			for j:=0;j<=2;j++{
				val := board[i + 3*(block/3)][(j+(3*block))%9]
				if val != '.'{
					if freq[val] != 0 {
						return false
					}
					freq[val]++
				}
			}
		}
		if block==8 {
			break
		}
		block++
	}
	return true
}
package main

import (
	"fmt"
	"math/rand"
)

func getRandomIndex(min int, max int) int {
	return rand.Intn(max-min+1) + min
}

func getSpin(reel []string, rows int, cols int) [][]string {
	result := make([][]string, rows)
	for i := range result {
		result[i] = []string{}
	}
	for col := 0; col < cols; col++ {
		selected := map[int]bool{}
		for row := 0; row < rows; row++ {
			for {
				randomIndex := getRandomIndex(0, len(reel)-1)
				if !selected[randomIndex] {
					selected[randomIndex] = true
					result[row] = append(result[row], reel[randomIndex])
					break
				}
			}
		}
	}
	return result
}

func printSpin(spin [][]string, multipliers map[string]uint, bet uint, balance *uint) {
	fmt.Println("\n-------------------------")

	winningLines := checkWin(spin, multipliers)
	for i, row := range spin {
		lineStr := ""
		for j, symbol := range row {
			lineStr += fmt.Sprintf(" %s ", symbol)
			if j != len(row)-1 {
				lineStr += "|"
			}
		}

		// Highlight middle row if win
		if i == 1 && winningLines[i] > 0 {
			fmt.Printf("> %s <\n", lineStr)
		} else {
			fmt.Println(lineStr)
		}
	}

	// Show winnings
	for i, multi := range winningLines {
		if multi > 0 {
			win := multi * bet
			*balance += win
			fmt.Printf("🎉 Line #%d won! ₹%d (%dx)\n", i+1, win, multi)
		}
	}

	fmt.Println("-------------------------")
}

func checkWin(spin [][]string, multiplier map[string]uint) []uint {
	lines := []uint{}
	for _, row := range spin {
		win := true
		checkSymbol := row[0]
		for _, symbol := range row[1:] {
			if checkSymbol != symbol {
				win = false
				break
			}
		}
		if win {
			lines = append(lines, multiplier[checkSymbol])
		} else {
			lines = append(lines, 0)
		}
	}
	return lines
}

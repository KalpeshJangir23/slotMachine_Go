package main

import "fmt"

func main() {
	// Symbols with frequency
	symbols := map[string]uint{
		"K": 6,
		"Q": 10,
		"J": 20,
		"A": 2,
	}

	// Multipliers for winnings
	multipliers := map[string]uint{
		"A": 20,
		"K": 10,
		"Q": 5,
		"J": 2,
	}

	symbolArr := generateSymbolArray(symbols)

	fmt.Println("🎰 Welcome to Kalpesh's Casino 🎰")
	player := getName()
	fmt.Printf("Welcome %s, let's play!\n\n", player)

	balance := uint(200)
	for balance > 0 {
		bet := getBet(balance)
		if bet == 0 {
			fmt.Println("👋 Thanks for playing, Goodbye!")
			break
		}

		balance -= bet
		spin := getSpin(symbolArr, 3, 3)

		printSpin(spin, multipliers, bet, &balance)
	}

	fmt.Printf("\n💰 You left with: ₹%d.\n", balance)
}

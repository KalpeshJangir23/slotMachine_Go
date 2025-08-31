package main

import "fmt"

func getName() string {
	var name string
	fmt.Printf("Enter your name: ")
	_, err := fmt.Scanln(&name)
	if err != nil {
		return "Guest"
	}
	return name
}

func getBet(balance uint) uint {
	var bet uint
	for {
		fmt.Printf("Enter your bet (0 to quit) [Balance = ₹%d]: ", balance)
		fmt.Scan(&bet)
		if bet > balance {
			fmt.Println("⚠️ Bet cannot be larger than balance.")
		} else {
			break
		}
	}
	return bet
}

func generateSymbolArray(symbols map[string]uint) []string {
	symbolArr := []string{}
	for symbol, count := range symbols {
		for i := 0; i < int(count); i++ {
			symbolArr = append(symbolArr, symbol)
		}
	}
	return symbolArr
}

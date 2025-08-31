# slotMachine_Go
A simple terminal-based slot machine game written in **Go**.

`go build main.go` => it builds the executeable binary file 
`./main` => to execute the file


## 📂 Project Structure
slotmachine/
├── main.go # Main game loop
├── utils.go # Helper functions (name, bet, symbols)
├── spin.go # Spin logic, print, check wins
└── README.md # Project info
## Image
![Folder Structure](./image.png)


🎮 Gameplay

Start with ₹200 balance.
Place a bet each round.
Symbols: A, K, Q, J
Multipliers:
A: 20x
K: 10x
Q: 5x
J: 2x

Wins happen when all 3 symbols in a row match.
```
 K | J | Q
> A | A | A <
 J | K | Q
```
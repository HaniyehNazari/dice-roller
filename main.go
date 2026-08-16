package main

import (
	"fmt"
	"math/rand"
)

func rollDice() int {
	return rand.Intn(6) + 1
}

func main() {
	fmt.Println("Welcome to my  Dice Roller")

	for i := 1; i <= 5; i++ {
		fmt.Println()
		fmt.Println("Roll", i)

		dice1 := rollDice()
		dice2 := rollDice()

		total := dice1 + dice2

		fmt.Println("Dice 1:", dice1)
		fmt.Println("Dice 2:", dice2)
		fmt.Println("Total:", total)

		if total >= 10 {
			fmt.Println("Great roll!")
		} else {
			fmt.Println("Try again!")
		}

		if dice1 == dice2 {
			fmt.Println("You rolled doubles!")
		} else {
			fmt.Println("Not doubles.")
		}
	}
}

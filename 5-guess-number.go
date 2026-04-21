package main

import (
	"fmt"
	"math/rand"
)

func main() {
	secret := rand.Intn(100) + 1
	var guess int

	fmt.Println("Угадай число от 1 до 100!")

	for {
		fmt.Print("Введите число: ")
		fmt.Scanln(&guess)

		if guess < secret {
			fmt.Println("Больше!")
		} else if guess > secret {
			fmt.Println("Меньше!")
		} else {
			fmt.Println("Поздравляю! Вы победили!")
			break
		}
	}
}

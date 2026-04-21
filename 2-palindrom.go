package main

import "fmt"


func main() {

	var text string

	fmt.Print("Введите строку: ")
	fmt.Scanln(&text)

	runes := []rune(text)

	isPalindrome := true

	for i := 0; i < len(runes)/2; i++ {
		if runes[i] != runes[len(runes)-1-i] {
			isPalindrome = false
			break
		}
	}

	if isPalindrome {
		fmt.Println("Строка является палиндромом.")
	} else {
		fmt.Println("Строка не является палиндромом.")
	}
}
package main

import "fmt"


func calculate(a, b float64, operator string) (float64, error) {

	switch operator {
	case "+":
		return a + b, nil
	case "-":
		return a - b, nil
	case "*":
		return a * b, nil
	case "/":
		if b == 0 {
			return 0, fmt.Errorf("деление на ноль")
		}
		return a / b, nil
	default:
		return 0, fmt.Errorf("неизвестная операция")
	}
}


func main() {

	var a, b float64
	var operator string

	fmt.Print("1. Введите число: ")
	fmt.Scanln(&a)
	fmt.Print("2. Введите число: ")
	fmt.Scanln(&b)
	fmt.Print("3. Введите оператор (+, -, /, *): ")
	fmt.Scanln(&operator)

	result, err := calculate(a, b, operator)

	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}

	fmt.Println("Результат:", result)
}

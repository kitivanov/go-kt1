package main

import (
	"fmt"
	"math/rand"
)

func main() {

	arrLen := 10
	numbers := make([]int, arrLen)

	for i := 0; i < arrLen; i++ {
		numbers[i] = rand.Intn(100) + 1
	}

	sum := 0
	min := numbers[0]
	max := numbers[0]

	for _, num := range numbers {

		sum += num

		if num < min {
			min = num
		}

		if num > max {
			max = num
		}
	}

	average := float64(sum) / float64(len(numbers))

	fmt.Println("Массив:", numbers)
	fmt.Println("Сумма:", sum)
	fmt.Println("Минимум:", min)
	fmt.Println("Максимум:", max)
	fmt.Println("Среднее:", average)
}

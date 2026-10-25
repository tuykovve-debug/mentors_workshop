package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var reader = bufio.NewReader(os.Stdin)

func readLine(prompt string) string {
	fmt.Print(prompt)

	line, err := reader.ReadString('\n')
	if err != nil && line == "" {
		fmt.Println("\nВвод завершён.")
		os.Exit(0)
	}
	return strings.TrimSpace(line)
}

func readPositiveInt(prompt string) int {
	for {
		v, err := strconv.Atoi(readLine(prompt))

		if err == nil && v >= 1 {
			return v
		}

		fmt.Println("Ошибка: введите целое число больше нуля")
	}
}

func readFloat(prompt string) float64 {
	for {
		s := strings.ReplaceAll(readLine(prompt), ",", ".")
		v, err := strconv.ParseFloat(s, 64)

		if err == nil {
			return v
		}

		fmt.Println("Ошибка: введите число.")
	}
}

func main() {
	fmt.Println("Максимум и минмум из N чисел")
	n := readPositiveInt("Введите количество чисел N: ")

	first := readFloat("Число 1: ")
	maxValue, minValue := first, first

	for i := 2; i <= n; i++ {
		x := readFloat(fmt.Sprintf("Число %d: ", i))

		if x > maxValue {
			maxValue = x
		}
		if x < minValue {
			minValue = x
		}
	}

	fmt.Printf("Максимальное значение: %g\n", maxValue)
	fmt.Printf("Минимальное значение: %g\n", minValue)
}

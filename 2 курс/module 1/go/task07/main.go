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
		fmt.Println("Ошибка: введите целое число больше нуля.")
	}
}

func main() {
	fmt.Println(" Сумма чисел от 1 до N, которые четные и делятся на 3")

	n := readPositiveInt("Введите N: ")

	sum := 0
	var matched []int

	for i := 1; i <= n; i++ {
		if i%2 == 0 && i%3 == 0 {
			sum += i
			matched = append(matched, i)
		}
	}

	if len(matched) == 0 {

		fmt.Printf("В диапазоне от 1 до %d нет подходящих чисел.Сумма: 0\n", n)

		return
	}

	fmt.Println("Подходящие числа:", matched)

	fmt.Printf("Сумма: %d\n", sum)
}

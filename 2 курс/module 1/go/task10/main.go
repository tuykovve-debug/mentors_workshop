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

func readInt(prompt string) int {
	for {
		v, err := strconv.Atoi(readLine(prompt))

		if err == nil {
			return v
		}

		fmt.Println("Ошибка: введите целое число.")
	}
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

type Stats struct {
	Sum, Max, Min, Even, Odd int
	Average                  float64
}

func calcStats(nums []int) Stats {
	s := Stats{Max: nums[0], Min: nums[0]}

	for _, x := range nums {
		s.Sum += x
		if x > s.Max {
			s.Max = x
		}
		if x < s.Min {
			s.Min = x
		}
		if x%2 == 0 {
			s.Even++
		} else {
			s.Odd++
		}
	}

	s.Average = float64(s.Sum) / float64(len(nums))
	return s
}

func main() {
	fmt.Println(" Статистика последовательности ")
	n := readPositiveInt("Введите количество чисел N: ")

	nums := make([]int, 0, n)
	for i := 1; i <= n; i++ {
		nums = append(nums, readInt(fmt.Sprintf("Число %d: ", i)))
	}

	s := calcStats(nums)

	fmt.Println("\nРезультаты:")
	fmt.Printf("Сумма:              %d\n", s.Sum)
	fmt.Printf("Среднее значение:   %.2f\n", s.Average)
	fmt.Printf("Максимум:           %d\n", s.Max)
	fmt.Printf("Минимум:            %d\n", s.Min)
	fmt.Printf("Чётных чисел:       %d\n", s.Even)
	fmt.Printf("Нечётных чисел:     %d\n", s.Odd)
}

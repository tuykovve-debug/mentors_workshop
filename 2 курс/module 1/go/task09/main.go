package main

import (
	"bufio"
	"fmt"
	"math"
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

func readAmount(prompt string, allowZero bool) int64 {
	for {
		s := strings.ReplaceAll(readLine(prompt), ",", ".")
		v, err := strconv.ParseFloat(s, 64)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			fmt.Println("Ошибка: введите число.")
			continue
		}
		kopecks := int64(math.Round(v * 100))
		if kopecks < 0 || (kopecks == 0 && !allowZero) {
			if allowZero {
				fmt.Println("Ошибка: сумма не может быть отрицательной.")
			} else {
				fmt.Println("Ошибка: сумма должна быть больше нуля.")
			}
			continue
		}
		return kopecks
	}
}

func formatMoney(kopecks int64) string {
	return fmt.Sprintf("%d.%02d руб.", kopecks/100, kopecks%100)
}

func main() {
	fmt.Println("Мини-банкомат")
	balance := readAmount("Введите начальный баланс: ", true)

	for {
		fmt.Println()
		fmt.Println("Выберите действие:")
		fmt.Println("1 —Посмотреть баланс")
		fmt.Println("2 — Пополнить баланс")
		fmt.Println("3 — Снять кэш")
		fmt.Println("0 — Выход")

		choice := readLine("Ваш выбор: ")

		switch choice {

		case "1":
			fmt.Println("Текущий баланс:", formatMoney(balance))
		case "2":
			amount := readAmount("Сумма пополнения: ", false)
			balance += amount
			fmt.Println("Баланс пополнен. Текущий баланс:", formatMoney(balance))
		case "3":
			amount := readAmount("Сумма снятия: ", false)
			if amount > balance {
				fmt.Println("Недостаточно средств. Доступно:", formatMoney(balance))
			} else {
				balance -= amount
				fmt.Println("Выдано:", formatMoney(amount))
				fmt.Println("Остаток на балансе:", formatMoney(balance))
			}
		case "0":

			fmt.Println("Спасибо за внимание. Пора на выход!")
			return
		default:
			fmt.Println("Неизвестная команда. Введите 1, 2, 3 или 0.")
		}
	}
}

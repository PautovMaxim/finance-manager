package main

import (
	"errors"
	"fmt"
)

func main() {
	menu:
	for {
		printMenu() 
		
		choice, err := readChoice()

		if err != nil {
			fmt.Println(err)
			continue
		}
		
		switch choice {
		case 1:
			fmt.Println("1. Добавить доход")
		case 2:
			fmt.Println("2. Добавить расход")
		case 3:
			fmt.Println("3. Посмотреть баланс")
		case 4:
			fmt.Println("4. История операций")
		case 5:
			fmt.Println("5. Статистика по категориям")
		case 0:
			break menu
		default:
			fmt.Println("Вы ввели некорректные данные, попробуйте ещё раз")
		}
	}
}

func printMenu() {
	fmt.Println("=== МЕНЕДЖЕР ЛИЧНЫХ ФИНАНСОВ ===")
	fmt.Println("1. Добавить доход")
	fmt.Println("2. Добавить расход")
	fmt.Println("3. Посмотреть баланс")
	fmt.Println("4. История операций")
	fmt.Println("5. Статистика по категориям")
	fmt.Println("0. Выход")
	fmt.Println("")
}

func readChoice() (int, error) {
	choice := 0

	fmt.Print("Выберите действие: ")
	_, err := fmt.Scan(&choice)

	if err != nil {
		var trash string
		fmt.Scanln(&trash)
		err = errors.New("некорректный ввод данных")
	}

	return choice, err
}
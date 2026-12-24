package main

import (
	"errors"
	"fmt"
)

func main() {
	revenues := map[string]int{
		"1. Зарплата": 0,
		"2. Подработка": 0, 
		"3. Подарок": 0,
		"4. Другое": 0,
	}

	expenses := map[string]int{
		"1. Продукты": 0,
		"2. Транспорт": 0,
		"3. Жильё": 0,
		"4. Развлечения": 0,
		"5. Другое": 0,
	}
	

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
			err = addRevenue(revenues)

			if err != nil {
				fmt.Println(err)
				continue
			}

			fmt.Println("Доход успешно добавлен!")

		case 2:
			err = addExpenses(expenses)
			
			if err != nil {
				fmt.Println(err)
				continue
			}
			
			fmt.Println("Расход успешно добавлен!")	
			
		case 3:
			totalRevenues := calculateTotal(revenues)
			totalExpenses := calculateTotal(expenses)
			outputBalance(totalRevenues, totalExpenses)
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

func addRevenue(revenues map[string]int) error {
	var sumRevenue int
	fmt.Print("Введите сумму дохода: ")
	_, err :=fmt.Scan(&sumRevenue)

	
	if err != nil {
		var trash string
		fmt.Scanln(&trash)
		err = errors.New("вы ввели некорректные данные")
		return err
	}
	if sumRevenue <= 0 {
		err = errors.New("вы ввели некорректные данные")
		return err
	}

	fmt.Println("")
	fmt.Println("1. Зарплата")
	fmt.Println("2. Подработка")
	fmt.Println("3. Подарок")
	fmt.Println("4. Другое")
	fmt.Println("")

	var choiceCategory int
	fmt.Print("Выберите категорию: ")
	_, err = fmt.Scan(&choiceCategory)

	if err != nil {
		var trash2 string
		fmt.Scanln(&trash2)
		err = errors.New("вы выбрали несуществующую категорию")
		return err
	}

	switch choiceCategory {
	case 1:
		revenues["1. Зарплата"] += sumRevenue
	case 2:
		revenues["2. Подработка"] += sumRevenue
	case 3:
		revenues["3. Подарок"] += sumRevenue
	case 4:
		revenues["4. Другое"] += sumRevenue
	default:
		err = errors.New("вы выбрали несуществующую категорию")
		return err
	}

	return nil
}

func calculateTotal(amounts map[string]int) int {
	sum := 0
	for _, value := range amounts {
		sum += value
	}
	return sum
}

func addExpenses(expenses map[string]int) error {
	var sumExpense int
	fmt.Print("Введите сумму расхода: ")
	_, err :=fmt.Scan(&sumExpense)

	if err != nil {
		var trash string
		fmt.Scanln(&trash)
		err = errors.New("вы ввели некорректные данные")
		return err
	}
	if sumExpense <= 0 {
		err = errors.New("вы ввели некорректные данные")
		return err
	}
	
	fmt.Println("")
	fmt.Println("1. Продукты")
	fmt.Println("2. Транспорт")
	fmt.Println("3. Жильё")
	fmt.Println("4. Развлечения")
	fmt.Println("5. Другое")
	fmt.Println("")

	var choiceCategory int
	fmt.Print("Выберите категорию: ")
	_, err = fmt.Scan(&choiceCategory)

	if err != nil {
		var trash2 string
		fmt.Scanln(&trash2)
		err = errors.New("вы выбрали несуществующую категорию")
		return err
	}

	switch choiceCategory {
	case 1:
		expenses["1. Продукты"] += sumExpense
	case 2:
		expenses["2. Транспорт"] += sumExpense
	case 3:
		expenses["3. Жильё"] += sumExpense
	case 4:
		expenses["4. Развлечения"] += sumExpense
	case 5:
		expenses["5. Другое"] += sumExpense
	default:
		err = errors.New("вы выбрали несуществующую категорию")
		return err
	}

	return nil
}

func outputBalance(totalRevenues int, totalExpenses int) {
	fmt.Println("=== БАЛАНС ===")
	fmt.Printf("Общие доходы: %d руб.\n", totalRevenues)
	fmt.Printf("Общие расходы: %d руб.\n", totalExpenses)
	fmt.Println("")
	balance := totalRevenues - totalExpenses
	fmt.Printf("Текущий баланс: %d руб.\n", balance)
}
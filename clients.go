package main // специализированные запросы или инфа по клиентам

import (
	"bufio"
	"fmt"
	"os"
	"postgresql/untils"
)

type Clients struct {
	ID      int16
	Name    string
	Formula string
}

// === РАБОТА ДАННЫМИ О КЛИЕНТАХ ===

func addClient() (string, string) {
	//берём клиента из бота (создаётся сразу со всеми параметрами)
	var name, formula string

	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("Введите название банка: ")
	if scanner.Scan() {
		name = scanner.Text()
	}

	fmt.Println("Введите формулу: ")
	if scanner.Scan() {
		formula = scanner.Text()
	}

	name = untils.Formatting(name)
	formula = untils.Formatting(formula)

	return name, formula
}

func changeClient(id uint8, name string, formula string) {

}

func deleteClient(id uint8, name string, formula string) {

}

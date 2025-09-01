package main // тут распространённые запросы SELECT, INSERT
import (
	"fmt"
	"log"
)

// INSERT - добавление данных
func (a *App) INSERT() string {
	// SQL-команда вставки — используем плейсхолдеры $1 и $2
	insertQuery := `INSERT INTO clients (name, formula) VALUES ($1, $2);`

	// === ВСТАВКА ДАННЫХ О КЛИЕНТАХ ===
	name, formula := addClient()

	// db.Exec выполняет INSERT-запрос без возврата данных
	_, err := a.db.Exec(insertQuery, name, formula)
	if err != nil {
		log.Fatalf("ошибка при заполнении таблицы %v", err)
	}

	str := fmt.Sprintln("Данные в таблицу успешно добавлены")

	return str
}

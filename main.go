package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq" // импорт драйвера, работает через database/sql - не пакет, отсюда _
)

func (app *App) beforeMain() error {
	// строка подключения чтобы драйвер понял к какой именно БД PostgreSQL подключаться
	// важно, что названия user, password ... и стиль написания стандартизированы
	//если не пишем host и port, то по умолчанию localhost и 5432
	connDB := "user=postgres password=qwe dbname=ww_bot sslmode=disable"

	// sql.Open создаёт объект подключения к базе данных.
	// ❗️Важно: он НЕ устанавливает реальное соединение сразу.
	// Он просто подготавливает доступ к базе — «дескриптор подключения».
	db, err := sql.Open("postgres", connDB) //тут опять-таки стандартизировано "postgres"
	if err != nil {
		log.Fatalln("ошибка при вызове дискроптора подключения")
	}

	// Теперь проверим реальное соединение с базой (ping).
	// Именно здесь происходит реальная попытка подключения.
	err = db.Ping()
	if err != nil {
		log.Fatalf("не удалось подключиться к базе данных: %v", err)
	}

	fmt.Println("Соединение: успешно")

	//сохраняем значение в экземпляр структуры App
	app.db = db

	return nil
}

func main() {
	app := &App{}
	if err := app.beforeMain(); err != nil {
		log.Fatal(err)
	}
	defer app.db.Close()

	insertCli := app.INSERT()

	fmt.Println(insertCli)
}

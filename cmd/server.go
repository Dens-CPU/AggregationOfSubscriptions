package main

import (
	"log"
	"net/http"
	"os"

	aggregationofsubscriptions "AggregationOfSubscriptions"
	"AggregationOfSubscriptions/pkg/api"
	"AggregationOfSubscriptions/pkg/postgres"

	_ "AggregationOfSubscriptions/docs"

	httpSwagger "github.com/swaggo/http-swagger"
)

func main() {
	//Подгрузка переменной окружения
	aggregationofsubscriptions.Load()

	//Получение значения переменной окружения
	dsn := os.Getenv("DB_DSN")

	//Подключение к БД
	db, err := postgres.New(dsn)
	if err != nil {
		log.Fatal("Ошибка подулючения к БД:", err)
	}
	defer db.Db.Close()

	// Инициализация API
	api := api.New(*db)

	// Подключение Swagger UI
	api.Router().PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	// Запуск сервера
	log.Println("Сервер работает на порту 8080...")
	err = http.ListenAndServe(":8080", api.Router())
	if err != nil {
		log.Fatal("Ошибка работы сервера:", err)
	}
}

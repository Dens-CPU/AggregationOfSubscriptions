package aggregationofsubscriptions

import (
	"log"

	"github.com/joho/godotenv"
)

func Load() {
	paths := []string{
		".env",
		"../.env",
		"../../.env",
	}

	for _, p := range paths {
		if err := godotenv.Load(p); err == nil {
			log.Println("Загружен файл .env:", p)
			return
		}
	}

	// Файл не найден, но переменные окружения могут быть заданы через Docker
	log.Println("Файл .env не обнаружен. Используются переменные окружения")
}

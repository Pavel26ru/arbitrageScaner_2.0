package main

import (
	"log"
	"net/http"

	"github.com/joho/godotenv"

	httpdto "github.com/Pavel26/scaner_2.0/internal/transport/http"

	// Регистрируем обработчики бирж через blank import, чтобы выполнились их init() функции
	_ "github.com/Pavel26/scaner_2.0/internal/exchange/bybit"
	_ "github.com/Pavel26/scaner_2.0/internal/exchange/gate"
)

func main() {
	// Загружаем .env
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️ .env не найден, использую переменные окружения")
	}

	// Ручка /start
	http.HandleFunc("/start", httpdto.StartHandler)
	http.HandleFunc("/stop", httpdto.StopHandler)

	log.Println("🔥 Сервер запущен на :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

package main

import (
	"fmt"
	"log"

	"github.com/Pavel26/scaner_2.0/internal/domain"
	"github.com/Pavel26/scaner_2.0/internal/exchange/gate"
)

func main() {
	log.Println("--- Запуск теста для Gate.io GetInstrumentInfo ---")

	// 1. Создаем клиент Gate.io
	// Конструктор New требует API-ключи, но для публичного эндпоинта
	// GetInstrumentInfo они не используются, поэтому передаем пустую структуру.
	var dummyKeys domain.APIKeys
	gateClient := gate.New(dummyKeys)

	// 2. Задаем тестовые данные
	const symbol = "SUNUSDT" // `formatSymbol` внутри клиента превратит это в SOL_USDT
	const deposit = 100.0

	log.Printf("Запрашиваем информацию по инструменту: %s с депозитом %f", symbol, deposit)

	// 3. Вызываем метод
	instrument, err := gateClient.GetInstrumentInfo(symbol, deposit)
	if err != nil {
		log.Fatalf("❌ Ошибка при вызове GetInstrumentInfo: %v", err)
	}

	// 4. Выводим результат
	log.Println("✅ Успешно получена информация об инструменте:")
	// Используем %+v для детального вывода всех полей структуры
	log.Printf("%+v\n", instrument)
	fmt.Println("--- Тест завершен ---")
}

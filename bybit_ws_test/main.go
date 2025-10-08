package main

import (
	"github.com/Pavel26/scaner_2.0/internal/domain"
	"github.com/Pavel26/scaner_2.0/internal/exchange/bybit"
	"log"
)

func main() {
	// Символ для подписки
	const symbol = "SOLUSDT"

	log.Printf("Запускаем WebSocket клиент для Bybit, символ: %s", symbol)

	// 1. Создаем экземпляр клиента Bybit.
	// Конструктор New требует API-ключи, но для публичного WebSocket-стрима
	// они не нужны, поэтому передаем пустую структуру.
	var dummyKeys domain.APIKeys
	bybitClient := bybit.New(dummyKeys)

	// 2. Вызываем метод подписки на стрим цен.
	// Метод возвращает канал, из которого мы будем читать цены.
	priceChannel, err := bybitClient.SubscribePriceStream(symbol)
	if err != nil {
		log.Fatalf("❌ Не удалось подписаться на стрим цен: %v", err)
	}

	log.Println("✅ Подписка на WebSocket-стрим успешно оформлена. Ожидаем цены...")

	// 3. Бесконечный цикл для чтения цен из канала.
	for price := range priceChannel {
		// price - это структура domain.Price
		log.Printf("[BYBIT] Тикер %s: Bid: %f, Ask: %f", price.Symbol, price.Bid, price.Ask)
	}

	log.Println("Канал цен был закрыт.")
}

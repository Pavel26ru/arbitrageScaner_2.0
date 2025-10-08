package main

import (
	"log"

	"github.com/Pavel26/scaner_2.0/internal/domain"
	"github.com/Pavel26/scaner_2.0/internal/exchange/gate"
)

func main() {
	// Символ для подписки
	const symbol = "SOLUSDT"

	log.Printf("Запускаем WebSocket клиент для Gate.io, символ: %s", symbol)

	// 1. Создаем экземпляр клиента Gate.io
	var dummyKeys domain.APIKeys
	gateClient := gate.New(dummyKeys)

	// 2. Вызываем метод подписки на стрим цен.
	priceChannel, err := gateClient.SubscribePriceStream(symbol)
	if err != nil {
		log.Fatalf("❌ Не удалось подписаться на стрим цен: %v", err)
	}

	log.Println("✅ Подписка на WebSocket-стрим успешно оформлена. Ожидаем цены...")

	// 3. Бесконечный цикл для чтения цен из канала.
	for price := range priceChannel {
		log.Printf("[GATE] Тикер %s: Bid = %f, Ask = %f", price.Symbol, price.Bid, price.Ask)
	}

	log.Println("Канал цен был закрыт.")
}

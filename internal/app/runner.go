// internal/app/runner.go
package app

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/Pavel26/scaner_2.0/internal/domain"
)

// RunScanner запускает полноценный, управляемый процесс сканирования.
// При отмене переданного контекста (ctx.Done()) все внутренние процессы (горутины) завершаются.
func RunScanner(ctx context.Context, exs map[string]domain.Exchange, req domain.StartRequest) {
	log.Println("🚀 Запуск полноценного сканера...")
	log.Printf("Биржи: %v | Монета: %s | Депозит: %.2f | Спред: %.2f\n",
		req.Exchanges, req.Coin, req.Deposit, req.Spread)

	// --- 1. Получаем информацию об инструментах ---
	for name, ex := range exs {
		if _, err := ex.GetInstrumentInfo(req.Coin, req.Deposit); err != nil {
			log.Printf("[%s] Ошибка при получении инструмента: %v. Сканирование не будет запущено.", name, err)
			return
		}
	}
	log.Println("✅ Информация об инструментах получена.")

	// --- 2. Создаем хранилище цен и подписываемся на стримы ---
	var wg sync.WaitGroup
	var mu sync.RWMutex
	latestPrices := make(map[string]domain.Price)

	for name, ex := range exs {
		priceCh, err := ex.SubscribePriceStream(req.Coin)
		if err != nil {
			log.Printf("[%s] Ошибка подписки на цены: %v. Сканирование не будет запущено.", name, err)
			return
		}

		wg.Add(1)
		// Запускаем горутину-слушатель для каждой биржи
		go func(exchangeName string, ch <-chan domain.Price) {
			defer wg.Done()
			log.Printf("[%s] Слушатель цен запущен.", exchangeName)
			for {
				select {
				case <-ctx.Done(): // Если пришел сигнал отмены, завершаем горутину
					log.Printf("[%s] Слушатель цен остановлен.", exchangeName)
					return
				case price, ok := <-ch:
					if !ok {
						log.Printf("[%s] Канал цен закрыт.", exchangeName)
						return
					}
					mu.Lock()
					latestPrices[exchangeName] = price
					mu.Unlock()
				}
			}
		}(name, priceCh)
	}
	log.Println("✅ Все слушатели цен запущены.")

	// --- 3. Запускаем главный цикл расчета спреда ---
	ticker := time.NewTicker(500 * time.Millisecond) // Частота расчета
	defer ticker.Stop()

	log.Println("✅ Запущен цикл расчета спреда.")
	for {
		select {
		case <-ctx.Done(): // Если пришел сигнал отмены, выходим из главного цикла
			log.Println("🌀 Завершение работы сканера...")
			wg.Wait() // Ждем, пока все слушатели цен корректно завершатся
			log.Println("✅ Сканер полностью остановлен.")
			return
		case <-ticker.C:
			mu.RLock()
			if len(latestPrices) < len(exs) {
				mu.RUnlock()
				continue // Ждем, пока не получим хотя бы по одной цене с каждой биржи
			}

			// Копируем цены для безопасной работы без долгой блокировки мьютекса
			prices := make(map[string]domain.Price, len(latestPrices))
			for k, v := range latestPrices {
				prices[k] = v
			}
			mu.RUnlock()

			// if len(prices) == 2 {
			// 	p1 := prices[req.Exchanges[0]]
			// 	p2 := prices[req.Exchanges[1]]
			//  // spread := (p1.Bid - p2.Ask) / p2.Ask * 100
			//  // log.Printf("Спред: %.4f%%", spread)
			// }
		}
	}
}

package bybit

import (
	"encoding/json"
	"fmt"
	"github.com/Pavel26/scaner_2.0/internal/app"
	"github.com/Pavel26/scaner_2.0/internal/domain"
	"github.com/gorilla/websocket"
	"log"
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// Init - выполняется при загрузке пакета
func init() {
	// Регистрируем биржу Bybit на фабрике
	app.RegisterExchange("bybit", New)
}

// Client — основной клиент для работы с Bybit API
type Client struct {
	keys domain.APIKeys // ключи API (если нужны)
}

type Connect struct {
	symbol    string
	bestBid   float64
	bestAsk   float64
	connected bool
	mu        sync.RWMutex
}

// New - Конструктор
func New(keys domain.APIKeys) domain.Exchange {
	return &Client{keys: keys}
}

// GetInstrumentInfo получает данные об инструменте с Bybit
func (c *Client) GetInstrumentInfo(symbol string, deposit float64) (domain.Instrument, error) {
	// URL для информации об инструменте и цене
	urlInstrument := fmt.Sprintf("https://api.bybit.com/v5/market/instruments-info?category=linear&symbol=%s", symbol)
	urlPrice := fmt.Sprintf("https://api.bybit.com/v5/market/tickers?category=linear&symbol=%s", symbol)

	// --- 1. Запрос данных о контракте ---
	resp, err := http.Get(urlInstrument)
	if err != nil {
		return domain.Instrument{}, fmt.Errorf("ошибка запроса инструмента: %w", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			log.Printf("[BYBIT] ошибка закрытия body: %v", err)
		}
	}()

	var instrumentResp RawInstrumentResponse
	if err := json.NewDecoder(resp.Body).Decode(&instrumentResp); err != nil {
		return domain.Instrument{}, fmt.Errorf("ошибка парсинга инструмента: %w", err)
	}

	if len(instrumentResp.Result.List) == 0 {
		return domain.Instrument{}, fmt.Errorf("инструмент %s не найден", symbol)
	}

	raw := instrumentResp.Result.List[0]

	// --- 2. Запрос актуальной цены ---
	respPrice, err := http.Get(urlPrice)
	if err != nil {
		return domain.Instrument{}, fmt.Errorf("ошибка запроса цены: %w", err)
	}
	defer func() {
		if err := respPrice.Body.Close(); err != nil {
			log.Printf("[BYBIT] ошибка закрытия body: %v", err)
		}
	}()

	var priceResp RawPriceResponse
	if err := json.NewDecoder(respPrice.Body).Decode(&priceResp); err != nil {
		return domain.Instrument{}, fmt.Errorf("ошибка парсинга цены: %w", err)
	}

	if len(priceResp.Result.List) == 0 {
		return domain.Instrument{}, fmt.Errorf("цена для %s не найдена", symbol)
	}

	price := priceResp.Result.List[0].Price

	// --- 3. Вычисление количества (qty) с округлением под шаг ---
	step, _ := strconv.ParseFloat(raw.LotSizeFilter.QtyStep, 64)
	rawQty := deposit / price

	stepDecimals := int(math.Round(-math.Log10(step)))
	scale := math.Pow10(stepDecimals)
	qtyInt := int64(rawQty * scale)
	qty := float64(qtyInt) / scale

	// --- 4. Преобразуем в унифицированную модель ---
	instrument := domain.Instrument{
		Symbol:      raw.Symbol,
		QtyStep:     step,
		MaxLeverage: parseLeverage(raw.LeverageFilter.MaxLeverage),
		TickSize:    0, // при желании можно тоже распарсить
	}

	// логирование только при отладке
	log.Printf("[BYBIT] %s | Step: %.8f | Qty: %.4f | Price: %.4f | Time: %s",
		instrument.Symbol, step, qty, price, time.Now().Format("15:04:05"))

	return instrument, nil
}

// вспомогательная функция для парсинга MaxLeverage
func parseLeverage(s string) float64 {
	lev, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return lev
}

// SubscribePriceStream подключается к WebSocket и возвращает канал с обновлениями цен
func (c *Client) SubscribePriceStream(symbol string) (<-chan domain.Price, error) {
	ch := make(chan domain.Price)

	go func() {
		defer close(ch)

		for {
			conn, _, err := websocket.DefaultDialer.Dial("wss://stream.bybit.com/v5/public/linear", nil)
			if err != nil {
				log.Printf("[BYBIT] WS connect error: %v, retry in 5s...", err)
				time.Sleep(5 * time.Second)
				continue
			}

			sub := map[string]interface{}{
				"op":   "subscribe",
				"args": []string{fmt.Sprintf("orderbook.1.%s", symbol)},
			}
			if err := conn.WriteJSON(sub); err != nil {
				log.Printf("[BYBIT] WS subscribe error: %v", err)
				conn.Close()
				continue
			}

			for {
				_, msg, err := conn.ReadMessage()
				if err != nil {
					log.Printf("[BYBIT] WS read error: %v, reconnecting...", err)
					conn.Close()
					break
				}

				var data struct {
					Topic string `json:"topic"`
					Data  struct {
						Bids [][]interface{} `json:"b"`
						Asks [][]interface{} `json:"a"`
					} `json:"data"`
				}
				if err := json.Unmarshal(msg, &data); err != nil {
					log.Printf("[BYBIT] WS unmarshal error: %v", err)
					continue
				}

				if len(data.Data.Bids) > 0 && len(data.Data.Asks) > 0 {
					bidStr, okBid := data.Data.Bids[0][0].(string)
					askStr, okAsk := data.Data.Asks[0][0].(string)
					if !okBid || !okAsk {
						continue
					}

					bid, errBid := strconv.ParseFloat(bidStr, 64)
					ask, errAsk := strconv.ParseFloat(askStr, 64)
					if errBid != nil || errAsk != nil {
						continue
					}

					ch <- domain.Price{
						Symbol: symbol,
						Bid:    bid,
						Ask:    ask,
						Time:   time.Now().Unix(),
					}
				}
			}
		}
	}()

	return ch, nil
}

func (b *Connect) GetPrice() (float64, float64) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.bestBid, b.bestAsk
}

func (b *Connect) IsConnected() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.connected
}

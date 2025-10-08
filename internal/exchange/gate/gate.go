package gate

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/Pavel26/scaner_2.0/internal/app"
	"github.com/Pavel26/scaner_2.0/internal/domain"
	"github.com/gorilla/websocket"
)

// init registers the Gate exchange with the factory.
func init() {
	app.RegisterExchange("gate", New)
}

// Client handles communication with the Gate.io API.
type Client struct {
	keys domain.APIKeys
}

// New creates a new Gate client.
func New(keys domain.APIKeys) domain.Exchange {
	return &Client{keys: keys}
}

// --- Local DTOs ---
type gateAPIInstrumentInfo struct {
	Name        string `json:"name"`
	QtyStep     string `json:"quanto_multiplier"`
	LeverageMax string `json:"leverage_max"`
	LastPrice   string `json:"last_price"`
}

type bookTickerMsg struct {
	Channel string            `json:"channel"`
	Event   string            `json:"event"`
	Result  *bookTickerResult `json:"result"`
}

// bookTickerResult contains the actual bid/ask data, matching the API response.
type bookTickerResult struct {
	S  string `json:"s"` // Symbol
	B  string `json:"b"` // Best Bid Price
	BQ int64  `json:"B"` // Best Bid Quantity
	A  string `json:"a"` // Best Ask Price
	AQ int64  `json:"A"` // Best Ask Quantity
}

// GetInstrumentInfo retrieves instrument details from Gate.io.
func (c *Client) GetInstrumentInfo(symbol string, deposit float64) (domain.Instrument, error) {
	urlws := fmt.Sprintf("https://api.gateio.ws/api/v4/futures/usdt/contracts/%s", formatSymbol(symbol))

	resp, err := http.Get(urlws)
	if err != nil {
		return domain.Instrument{}, fmt.Errorf("gate: error fetching instrument info: %w", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			log.Printf("[GATE] ошибка закрытия body: %v", err)
		}
	}()

	var apiResp gateAPIInstrumentInfo
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return domain.Instrument{}, fmt.Errorf("gate: error decoding instrument info: %w", err)
	}

	// --- Parse static instrument data ---
	qtyStep, _ := strconv.ParseFloat(apiResp.QtyStep, 64)
	leverage, _ := strconv.ParseFloat(apiResp.LeverageMax, 64)

	instrument := domain.Instrument{
		Symbol:      apiResp.Name,
		QtyStep:     qtyStep,
		MaxLeverage: leverage,
	}

	// --- Add Qty calculation logic ---
	price, err := strconv.ParseFloat(apiResp.LastPrice, 64)
	if err != nil {
		return domain.Instrument{}, fmt.Errorf("gate: error parsing price '%s': %w", apiResp.LastPrice, err)
	}

	if price > 0 && qtyStep > 0 {
		rawQty := deposit / price

		stepDecimals := int(math.Round(-math.Log10(qtyStep)))
		scale := math.Pow10(stepDecimals)
		qtyInt := int64(rawQty * scale)
		qty := float64(qtyInt) / scale

		log.Printf("[GATE] %s | Deposit: %.2f | Price: %.2f | Raw Qty: %f | Rounded Qty: %f | Step: %f",
			instrument.Symbol, deposit, price, rawQty, qty, qtyStep)
	}

	return instrument, nil
}

// SubscribePriceStream connects to the Gate.io WebSocket for price updates.
func (c *Client) SubscribePriceStream(symbol string) (<-chan domain.Price, error) {
	priceCh := make(chan domain.Price)

	go func() {
		defer close(priceCh)
		for {
			u := url.URL{Scheme: "wss", Host: "fx-ws.gateio.ws", Path: "/v4/ws/usdt"}
			dialer := websocket.Dialer{
				EnableCompression: true,
				HandshakeTimeout:  15 * time.Second,
			}
			conn, _, err := dialer.Dial(u.String(), nil)
			if err != nil {
				log.Printf("[GATE] Connection error: %v, retrying in 5 seconds...", err)
				time.Sleep(5 * time.Second)
				continue
			}

			subMsg := map[string]interface{}{
				"time":    time.Now().Unix(),
				"channel": "futures.book_ticker",
				"event":   "subscribe",
				"payload": []string{formatSymbol(symbol)},
			}
			if err := conn.WriteJSON(subMsg); err != nil {
				log.Printf("[GATE] Subscribe error: %v", err)
				conn.Close()
				time.Sleep(5 * time.Second)
				continue
			}
			log.Printf("[GATE] Subscribed to %s", symbol)

			pingTicker := time.NewTicker(20 * time.Second)
			defer pingTicker.Stop()

			// Goroutine for pings
			go func() {
				for range pingTicker.C {
					if err := conn.WriteMessage(websocket.TextMessage, []byte("ping")); err != nil {
						log.Printf("[GATE] Ping error: %v", err)
						return
					}
				}
			}()

			for {
				conn.SetReadDeadline(time.Now().Add(30 * time.Second))

				var msg bookTickerMsg
				if err := conn.ReadJSON(&msg); err != nil {
					log.Printf("[GATE] Read error: %v, reconnecting...", err)
					break
				}

				if msg.Channel != "futures.book_ticker" || msg.Event != "update" || msg.Result == nil {
					continue
				}

				res := msg.Result
				if res.B != "" && res.A != "" && res.S == formatSymbol(symbol) {
					bid, errBid := strconv.ParseFloat(res.B, 64)
					ask, errAsk := strconv.ParseFloat(res.A, 64)
					if errBid == nil && errAsk == nil {
						priceCh <- domain.Price{
							Symbol: symbol,
							Bid:    bid,
							Ask:    ask,
							Time:   time.Now().Unix(),
						}
					}
				}
			}

			conn.Close()
			log.Printf("[GATE] Connection closed, reconnecting in 5 seconds...")
			time.Sleep(5 * time.Second)
		}
	}()

	return priceCh, nil
}

// formatSymbol helper function
func formatSymbol(symbol string) string {
	if len(symbol) <= 4 {
		return symbol
	}
	base := symbol[:len(symbol)-4]
	quote := symbol[len(symbol)-4:]
	return base + "_" + quote
}

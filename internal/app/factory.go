// internal/app/factory.go
package app

import (
	"fmt"
	"github.com/Pavel26/scaner_2.0/internal/domain"
)

// ExchangeConstructor — функция, создающая клиента биржи.
type ExchangeConstructor func(keys domain.APIKeys) domain.Exchange

// exchangeRegistry — глобальный реестр всех зарегистрированных бирж.
var exchangeRegistry = make(map[string]ExchangeConstructor)

// RegisterExchange — вызывается из init() каждой биржи (Bybit, Gate, Binance...).
func RegisterExchange(name string, constructor ExchangeConstructor) {
	exchangeRegistry[name] = constructor
}

// NewExchange — фабрика: создаёт нужную биржу по имени.
func NewExchange(name string, keys domain.APIKeys) (domain.Exchange, error) {
	constructor, ok := exchangeRegistry[name]
	if !ok {
		return nil, fmt.Errorf("биржа '%s' не зарегистрирована", name)
	}
	return constructor(keys), nil
}

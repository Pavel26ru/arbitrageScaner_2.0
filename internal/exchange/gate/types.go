package gate

type RawInstrument struct {
	Symbol      string `json:"name"`
	MaxLeverage string `json:"leverage_max"`
	Price       string `json:"mark_price"`
	QtyStep     string `json:"quanto_multiplier"`
}

type RawInstrumentResponse struct {
	Result []RawInstrument `json:"result"`
}

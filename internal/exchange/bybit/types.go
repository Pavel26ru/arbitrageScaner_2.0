package bybit

type LotSizeFilter struct {
	QtyStep string `json:"qtyStep"`
}

type LeverageFilter struct {
	MaxLeverage  string `json:"maxLeverage"`
	MinLeverage  string `json:"minLeverage"`
	LeverageStep string `json:"leverageStep"`
}

type RawInstrument struct {
	Symbol         string         `json:"symbol"`
	LotSizeFilter  LotSizeFilter  `json:"lotSizeFilter"`
	LeverageFilter LeverageFilter `json:"leverageFilter"`
}

type RawInstrumentResponse struct {
	Result struct {
		List []RawInstrument `json:"list"`
	} `json:"result"`
}

type RawPriceInstrument struct {
	Price float64 `json:"markPrice,string"`
}

type RawPriceResponse struct {
	Result struct {
		List []RawPriceInstrument `json:"list"`
	} `json:"result"`
}

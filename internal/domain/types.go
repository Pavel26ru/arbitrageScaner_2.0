package domain

type Instrument struct {
	Symbol      string
	QtyStep     float64
	MaxLeverage float64
	TickSize    float64
}

type APIKeys struct {
	APIKey string
	Secret string
}

type Exchange interface {
	GetInstrumentInfo(symbol string, deposit float64) (Instrument, error)
	SubscribePriceStream(symbol string) (<-chan Price, error)
}

type Price struct {
	Symbol string
	Bid    float64
	Ask    float64
	Time   int64
}

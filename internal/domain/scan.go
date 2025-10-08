package domain

type Scan struct {
	Ex1         string
	Ex2         string
	QtyEx1      float64
	QtyEx2      float64
	Symbol      string
	Spread      float64
	CloseSpread float64
	Deposit     float64
	OrderList   []string
}

type ActiveScan struct {
	Scan []*Scan
}

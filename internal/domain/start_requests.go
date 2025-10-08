package domain

type StartRequest struct {
	Exchanges   []string `json:"exchanges"`
	Spread      float64  `json:"spread"`
	CloseSpread float64  `json:"closeSpread"`
	Deposit     float64  `json:"deposit"`
	Coin        string   `json:"coin"`
}

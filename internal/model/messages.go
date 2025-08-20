package model

type OrderMessage struct {
	Event string      `json:"e"`
	Type  string      `json:"t"`
	Data  interface{} `json:"d"`
}

type OrderDetails struct {
	OrderID     int     `json:"order_id"`
	Type        int     `json:"type"`
	Price       float64 `json:"price"`
	Time        int64   `json:"time"`
	Volume      int     `json:"volume"`
	Instrument  string  `json:"instrument"`
	Profit      float64 `json:"profit"`
	SL          float64 `json:"sl"`
	TP          float64 `json:"tp"`
	Comment     string  `json:"comment"`
	MagicNumber int     `json:"magic_number"`
	Commission  float64 `json:"commission"`
	Swap        float64 `json:"swap"`
	Reason      int     `json:"reason"`
}

type PriceMessage struct {
	Time       int64   `json:"t"`
	Instrument string  `json:"i"`
	Bid        float64 `json:"b"`
	Ask        float64 `json:"a"`
}

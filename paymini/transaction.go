package main

import "time"

type Transaction struct {
	ID          string
	ProviderTx  string
	PaymentType string
	Amount      float64
	Status      string //SUCCESS, FAILED, REFUNDED
	Message     string
	Timestamp   time.Time
	Meta        map[string]string
}

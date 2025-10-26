package main

import (
	"errors"
	"fmt"
	"time"
)

type PaymentProcessor interface {
	Process(payment PaymentRequest) (PaymentResult, error)
	ProviderName() string
}

type Gateway struct {
	store      Store
	ccProc     PaymentProcessor
	ppProc     PaymentProcessor
	cryptoProc PaymentProcessor
}

func NewGateway(s Store) *Gateway {
	return &Gateway{
		store:      s,
		ccProc:     NewCreditCardProcessor(),
		ppProc:     NewPaypalProcessor(),
		cryptoProc: NewCryptoProcessor(),
	}
}

type PaymentRequest struct {
	PaymentType string
	Details     map[string]string
	Amount      float64
}

type PaymentResult struct {
	Success       bool
	TransactionID string
	Message       string
}

func (g *Gateway) MakePayment(req PaymentRequest) (Transaction, error) {
	var proc PaymentProcessor
	switch req.PaymentType {
	case "credit":
		proc = g.ccProc
	case "paypal":
		proc = g.ppProc
	case "crypto":
		proc = g.cryptoProc
	default:
		return Transaction{}, errors.New("unknown payment type")
	}

	res, err := proc.Process(req)
	t := Transaction{
		ID:          generateID(),
		PaymentType: proc.ProviderName(),
		Amount:      req.Amount,
		Status:      "FAILED",
		Message:     fmt.Sprintf("%v", err),
		Timestamp:   time.Now(),
	}
	if err == nil && res.Success {
		t.Status = "SUCCESS"
		t.Message = res.Message
		if res.TransactionID != "" {
			t.ProviderTx = res.TransactionID
		}
	}
	if storeErr := g.store.Save(t); storeErr != nil {
		return t, fmt.Errorf("store save failed: %w", storeErr)
	}
	if err != nil {
		return t, err
	}
	return t, nil
}

// RefundTransaction
func (g *Gateway) RefundTransaction(origID string) (Transaction, error) {
	orig, err := g.store.GetByID(origID)
	if err != nil {
		return Transaction{}, err
	}
	if orig.Status != "SUCCESS" {
		return Transaction{}, errors.New("only successful transactions can be refunded")
	}

	orig.Status = "REFUNDED"
	if err := g.store.Update(orig); err != nil {
		return Transaction{}, err
	}

	refund := Transaction{
		ID:          generateID(),
		PaymentType: "Refund",
		Amount:      -orig.Amount,
		Status:      "SUCCESS",
		Message:     fmt.Sprintf("Refund for %s", orig.ID),
		Timestamp:   time.Now(),
		ProviderTx:  "",
		Meta:        map[string]string{"ref_for": orig.ID},
	}
	if err := g.store.Save(refund); err != nil {
		return refund, err
	}
	return refund, nil
}

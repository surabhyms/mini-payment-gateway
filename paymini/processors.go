package main

import (
	"errors"
	"fmt"
	"strconv"
	"time"
)

// CreditCard Processor
type CreditCardProcessor struct{}

func NewCreditCardProcessor() *CreditCardProcessor  { return &CreditCardProcessor{} }
func (c *CreditCardProcessor) ProviderName() string { return "CreditCard" }

func (c *CreditCardProcessor) Process(req PaymentRequest) (PaymentResult, error) {

	card := req.Details["card_number"]
	cvv := req.Details["cvv"]
	exp := req.Details["expiry"]

	if len(card) != 16 {
		return PaymentResult{Success: false}, errors.New("card number must be 16 digits")
	}
	if len(cvv) != 3 {
		return PaymentResult{Success: false}, errors.New("cvv must be 3 digits")
	}
	if exp == "" {
		return PaymentResult{Success: false}, errors.New("expiry required")
	}
	// fake processing delay
	time.Sleep(300 * time.Millisecond)

	lastDigit := card[len(card)-1]
	n, _ := strconv.Atoi(string(lastDigit))
	if n%2 == 0 {
		return PaymentResult{Success: true, TransactionID: fmt.Sprintf("cc-%d", time.Now().UnixNano()), Message: "Authorized"}, nil
	}
	return PaymentResult{Success: false}, errors.New("card declined")
}

// PayPal Processor
type PaypalProcessor struct{}

func NewPaypalProcessor() *PaypalProcessor      { return &PaypalProcessor{} }
func (p *PaypalProcessor) ProviderName() string { return "PayPal" }

func (p *PaypalProcessor) Process(req PaymentRequest) (PaymentResult, error) {
	email := req.Details["email"]
	if email == "" {
		return PaymentResult{Success: false}, errors.New("paypal email required")
	}
	time.Sleep(200 * time.Millisecond)
	return PaymentResult{Success: true, TransactionID: fmt.Sprintf("pp-%d", time.Now().UnixNano()), Message: "PayPal payment completed"}, nil
}

// Crypto Processor
type CryptoProcessor struct{}

func NewCryptoProcessor() *CryptoProcessor      { return &CryptoProcessor{} }
func (c *CryptoProcessor) ProviderName() string { return "Crypto" }

func (c *CryptoProcessor) Process(req PaymentRequest) (PaymentResult, error) {
	addr := req.Details["address"]
	if addr == "" {
		return PaymentResult{Success: false}, errors.New("crypto address required")
	}
	time.Sleep(250 * time.Millisecond)
	return PaymentResult{Success: true, TransactionID: fmt.Sprintf("cr-%d", time.Now().UnixNano()), Message: "Crypto tx broadcasted"}, nil
}

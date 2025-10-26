package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

var idCounter uint64

func generateID() string {
	n := atomic.AddUint64(&idCounter, 1)
	return fmt.Sprintf("tx-%d-%d", time.Now().UnixNano(), n)
}

var reader = bufio.NewReader(os.Stdin)

func readLine(prompt string) string {
	fmt.Print(prompt)
	s, _ := reader.ReadString('\n')
	return strings.TrimSpace(s)
}

func readChoice(prompt string) string {
	return readLine(prompt)
}

func readFloat(prompt string) float64 {
	for {
		s := readLine(prompt)
		f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
		if err != nil {
			fmt.Println("Please enter a valid number.")
			continue
		}
		return f
	}
}

func handleCreditCard(gw *Gateway) {
	fmt.Println()
	card := readLine("Enter Card Number (16 digits): ")
	cvv := readLine("Enter CVV (3 digits): ")
	exp := readLine("Enter Expiry (MM/YY): ")
	amount := readFloat("Enter Amount: ")

	req := PaymentRequest{
		PaymentType: "credit",
		Details: map[string]string{
			"card_number": card,
			"cvv":         cvv,
			"expiry":      exp,
		},
		Amount: amount,
	}
	tx, err := gw.MakePayment(req)
	if err != nil {
		fmt.Println("Payment failed:", err)
	}
	printTransaction(tx)
}

func handlePaypal(gw *Gateway) {
	fmt.Println()
	email := readLine("Enter PayPal Email: ")
	amount := readFloat("Enter Amount: ")
	req := PaymentRequest{
		PaymentType: "paypal",
		Details:     map[string]string{"email": email},
		Amount:      amount,
	}
	tx, err := gw.MakePayment(req)
	if err != nil {
		fmt.Println("Payment failed:", err)
	}
	printTransaction(tx)
}

func handleCrypto(gw *Gateway) {
	fmt.Println()
	addr := readLine("Enter Crypto Address: ")
	amount := readFloat("Enter Amount: ")
	req := PaymentRequest{
		PaymentType: "crypto",
		Details:     map[string]string{"address": addr},
		Amount:      amount,
	}
	tx, err := gw.MakePayment(req)
	if err != nil {
		fmt.Println("Payment failed:", err)
	}
	printTransaction(tx)
}

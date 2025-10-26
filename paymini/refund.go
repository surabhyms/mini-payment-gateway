package main

import (
	"fmt"
	"strconv"
)

func handleRefund(gw *Gateway) {
	id := readLine("Enter original transaction ID to refund: ")
	refund, err := gw.RefundTransaction(id)
	if err != nil {
		fmt.Println("Refund failed:", err)
		return
	}
	fmt.Println("Refund successful. Refund transaction created:")
	printTransaction(refund)
}

func showTransactions(store Store) {
	txs := store.GetAll()
	if len(txs) == 0 {
		fmt.Println("No transactions yet.")
		return
	}
	for i, t := range txs {
		fmt.Printf("%d) ID: %s | Type: %s | Amount: %s | Status: %s | Time: %s\n",
			i+1, t.ID, t.PaymentType, formatAmount(t.Amount), t.Status, t.Timestamp.Format("2006-01-02 15:04:05"))
		if t.Meta != nil {
			if ref, ok := t.Meta["ref_for"]; ok {
				fmt.Printf("     (Refund for: %s)\n", ref)
			}
		}
	}
}

func printTransaction(t Transaction) {
	fmt.Printf("ID: %s\n", t.ID)
	fmt.Printf("Type: %s\n", t.PaymentType)
	fmt.Printf("Amount: %s\n", formatAmount(t.Amount))
	fmt.Printf("Status: %s\n", t.Status)
	fmt.Printf("Message: %s\n", t.Message)
	fmt.Printf("Time: %s\n", t.Timestamp.Format("2006-01-02 15:04:05"))
	if t.ProviderTx != "" {
		fmt.Printf("\nProvider Tx: %s\n", t.ProviderTx)
	}
}

func formatAmount(a float64) string {
	return strconv.FormatFloat(a, 'f', 2, 64)
}

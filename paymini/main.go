package main

import (
	"fmt"
)

func main() {
	store := NewMemoryStore()
	gw := NewGateway(store)

	for {
		fmt.Println()
		fmt.Println("Select Payment Method:")
		fmt.Println("1. Credit Card")
		fmt.Println("2. PayPal")
		fmt.Println("3. Cryptocurrency")
		fmt.Println("4. Refund")
		fmt.Println("5. Show my transactions")
		fmt.Println("6. Exit")
		fmt.Println()
		choice := readChoice("Enter your choice: ")

		switch choice {
		case "1":
			handleCreditCard(gw)
		case "2":
			handlePaypal(gw)
		case "3":
			handleCrypto(gw)
		case "4":
			handleRefund(gw)
		case "5":
			showTransactions(store)
		case "6":
			fmt.Println("Goodbye.")
			return
		default:
			fmt.Println("Invalid choice — try again.")
		}
	}
}

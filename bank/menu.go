package bank

import (
	"bufio"
	"fmt"
	"math"
	"strconv"
	"strings"
)

func RunMenu(reader *bufio.Reader, acc *BankAccount) {
	for {
		fmt.Printf("\n=== Bank: %s (%s) ===\n", acc.HolderName, acc.AccountNumber)
		fmt.Println("1. Deposit")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Balance")
		fmt.Println("4. Transaction history")
		fmt.Println("0. Back")
		fmt.Print("Choose: ")

		choice, ok := readInput(reader)
		if !ok {
			return
		}

		switch choice {
		case "1":
			amount, valid := readAmount(reader)
			if !valid {
				continue
			}
			if err := acc.Deposit(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Deposited %.2f\n", amount)
			}

		case "2":
			amount, valid := readAmount(reader)
			if !valid {
				continue
			}
			if err := acc.Withdraw(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Withdrew %.2f\n", amount)
			}

		case "3":
			fmt.Printf("Balance: %.2f\n", acc.GetBalance())

		case "4":
			if len(acc.Transactions) == 0 {
				fmt.Println("No transactions yet.")
			}
			for i, t := range acc.Transactions {
				fmt.Printf("%d. %s %.2f\n", i+1, t.Type, t.Amount)
			}

		case "0":
			return

		default:
			fmt.Println("Invalid choice.")
		}
	}
}

func readAmount(reader *bufio.Reader) (float64, bool) {
	fmt.Print("Amount: ")
	text, _ := readInput(reader)

	amount, err := strconv.ParseFloat(text, 64)
	if err != nil || math.IsNaN(amount) || math.IsInf(amount, 0) {
		fmt.Println("Error: please enter a number")
		return 0, false
	}
	return amount, true
}

func readInput(reader *bufio.Reader) (string, bool) {
	input, err := reader.ReadString('\n')
	if err != nil && input == "" {
		return "", false
	}
	return strings.TrimSpace(input), true
}

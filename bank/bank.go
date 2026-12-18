package bank

import (
	"bufio"
	"errors"
	"fmt"
	"strings"
)

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	transactions  []string
}

func NewBankAccount(accNum, holder string) *BankAccount {
	return &BankAccount{AccountNumber: accNum, HolderName: holder}
}

func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return errors.New("amount must be greater than 0")
	}
	a.Balance += amount
	a.transactions = append(a.transactions, fmt.Sprintf("deposit +%.2f", amount))
	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return errors.New("amount must be greater than 0")
	}
	if amount > a.Balance {
		return errors.New("insufficient balance")
	}
	a.Balance -= amount
	a.transactions = append(a.transactions, fmt.Sprintf("withdraw -%.2f", amount))
	return nil
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}

func (a *BankAccount) Transactions() []string {
	return a.transactions
}

func RunMenu(scanner *bufio.Scanner) {
	acc := NewBankAccount("KZ01", "Alikhan")
	readLine := func(prompt string) string {
		fmt.Print(prompt)
		if scanner.Scan() {
			return strings.TrimSpace(scanner.Text())
		}
		return ""
	}
	for {
		fmt.Println("\nBank: 1. Deposit 2. Withdraw 3. Balance 4. History 0. Back")
		switch readLine("> ") {
		case "1":
			var amt float64
			fmt.Sscan(readLine("Amount: "), &amt)
			if err := acc.Deposit(amt); err != nil {
				fmt.Println("Error:", err)
			}
		case "2":
			var amt float64
			fmt.Sscan(readLine("Amount: "), &amt)
			if err := acc.Withdraw(amt); err != nil {
				fmt.Println("Error:", err)
			}
		case "3":
			fmt.Printf("Balance: %.2f\n", acc.GetBalance())
		case "4":
			for _, tx := range acc.Transactions() {
				fmt.Println(tx)
			}
		case "0":
			return
		}
	}
}

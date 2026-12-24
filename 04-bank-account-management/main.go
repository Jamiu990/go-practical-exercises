package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
	"unicode"
)

type BankAccount struct {
	accountNumber string
	owner         string
	balance       float64
	interestRate  float64
}

func (account *BankAccount) Deposit(amount float64) (float64, error) {
	if amount <= 0 {
		return account.balance, fmt.Errorf("deposit amount must be greater than zero")
	}

	account.balance += amount
	return account.balance, nil
}

func (account *BankAccount) Withdraw(amount float64) (float64, error) {
	if amount <= 0 {
		return account.balance, fmt.Errorf("withdrawal amount must be greater than zero")
	}

	if amount > account.balance {
		return account.balance, fmt.Errorf("insufficient funds")
	}

	account.balance -= amount
	return account.balance, nil
}

func (account *BankAccount) AnnualInterest() (float64, error) {
	interest := account.balance * account.interestRate
	return interest, nil
}

func (account *BankAccount) DisplayAccountDetails() {
	fmt.Println("=========================================")
	fmt.Println("Account Number:", account.accountNumber)
	fmt.Println("Owner:", account.owner)
	fmt.Printf("Balance: %.2f\n", account.balance)
	fmt.Printf("Interest Rate: %.2f\n", account.interestRate)
	fmt.Println("=========================================")
}

func (account *BankAccount) ApplyAnnualInterest() (float64, error) {
	interest := float64(account.balance) * account.interestRate
	account.balance += interest
	return interest, nil
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	accounts := []*BankAccount{
		{
			accountNumber: "1234567890",
			owner:         "Oluremi Alabi",
			balance:       10000,
			interestRate:  0.05,
		},
		{
			accountNumber: "0987654321",
			owner:         "Jamiu Sanni",
			balance:       5000000,
			interestRate:  0.03,
		},
		{
			accountNumber: "1122334455",
			owner:         "Aisha Bello",
			balance:       250000,
			interestRate:  0.04,
		},
	}

	for {
		fmt.Println("=========================================")
		fmt.Println("     BANK ACCOUNT MANAGEMENT SYSTEM")
		fmt.Println("=========================================")
		fmt.Println("1. Create New Account")
		fmt.Println("2. View All Accounts")
		fmt.Println("3. View Account Details")
		fmt.Println("4. Deposit Money")
		fmt.Println("5. Withdraw Money")
		fmt.Println("6. Transfer Money")
		fmt.Println("7. Calculate Annual Interest")
		fmt.Println("8. Apply Annual Interest")
		fmt.Println("9. Exit")
		fmt.Println("=========================================")

		choice, err := readString(scanner, "Enter your choice: ")
		if err != nil {
			if err == io.EOF {
				fmt.Println("\nExiting program.")
				return
			}

			fmt.Println("Error reading choice:", err)
			continue
		}

		switch choice {
		case "1":
			// Create New Account
			newAccount, err := createAccount(accounts, scanner)
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}
			accounts = append(accounts, newAccount)
			fmt.Println("Account created successfully!")
		case "2":
			// View all accounts
			for _, account := range accounts {
				account.DisplayAccountDetails()
			}
		case "3":
			// View account details
			_, account, err := bankVerify(accounts, scanner, "Enter account number: ")
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			account.DisplayAccountDetails()
		case "4":
			// Deposit Money
			_, account, err := bankVerify(accounts, scanner, "Enter account number: ")
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			amount, err := readFloat(scanner, "Enter amount to deposit: ", 0)
			if err != nil {
				fmt.Println("Error reading amount:", err)
				continue
			}

			newBalance, err := account.Deposit(amount)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Deposit successful. New balance: %.2f\n", newBalance)
			}
		case "5":
			// Withdraw Money
			_, account, err := bankVerify(accounts, scanner, "Enter account number: ")
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			withdrawAmount, err := readFloat(scanner, "Enter amount to withdraw: ", 0)
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			newBalance, err := account.Withdraw(withdrawAmount)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Withdrawal successful. New balance: %.2f\n", newBalance)
			}
		case "6":
			// transfer money
			senderBalance, beneficiaryBalance, err := transferMoney(accounts, scanner)
			if err != nil {
				fmt.Println(err)
				continue
			} else {
				fmt.Printf("Withdrawal successful. Sender balance: %.2f\n", senderBalance)
				fmt.Printf("Transfer successful. Beneficiary balance: %.2f\n", beneficiaryBalance)
			}
		case "7":
			// Calculate Annual Interest
			_, account, err := bankVerify(accounts, scanner, "Enter account number: ")
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			annualInterest, err := account.AnnualInterest()
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Annual interest: %.2f\n", annualInterest)
			}
		case "8":
			_, account, err := bankVerify(accounts, scanner, "Enter account number: ")
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			appliedInterest, err := account.ApplyAnnualInterest()
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Interest applied: %.2f New Account balance is: %.2f\n", appliedInterest, account.balance)
			}
		case "9":
			fmt.Println("Exiting...")
			return
		default:
			fmt.Println("Invalid choice. Please try again.")
		}
	}
}

func readLine(scanner *bufio.Scanner, prompt string) (string, error) {
	fmt.Print(prompt)

	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return "", err
		}

		return "", io.EOF
	}

	return strings.TrimSpace(scanner.Text()), nil
}

func readString(scanner *bufio.Scanner, prompt string) (string, error) {
	for {
		input, err := readLine(scanner, prompt)

		if err != nil {
			return "", err
		}

		if input != "" {
			return input, nil
		}

		fmt.Println("Input cannot be empty. Please try again.")
	}
}

func readInt(scanner *bufio.Scanner, prompt string) (int64, error) {
	for {
		input, err := readLine(scanner, prompt)
		if err != nil {
			return 0, err
		}

		val, err := strconv.ParseInt(input, 10, 64)
		if err == nil && val >= 0 {
			return val, nil
		}

		fmt.Println("Invalid input. Please enter a non-negative whole number.")
	}
}

func readFloat(scanner *bufio.Scanner, prompt string, min float64) (float64, error) {
	for {
		input, err := readLine(scanner, prompt)
		if err != nil {
			return 0, err
		}

		val, err := strconv.ParseFloat(input, 64)
		if err == nil && val > min && !math.IsNaN(val) && !math.IsInf(val, 0) {
			return val, nil
		}
		fmt.Printf("Invalid input. Please enter a number greater than %.2f\n", min)
	}
}

func findAccount(accounts []*BankAccount, accNumber string) (*BankAccount, error) {
	for _, account := range accounts {
		if account.accountNumber == accNumber {
			return account, nil
		}
	}

	return nil, fmt.Errorf("account %s was not found", accNumber)
}

func bankVerify(accounts []*BankAccount, scanner *bufio.Scanner, prompt string) (string, *BankAccount, error) {
	accNumber, err := readString(scanner, prompt)
	if err != nil {
		return accNumber, nil, err
	}

	account, err := findAccount(accounts, accNumber)
	if err != nil {
		return accNumber, account, err
	}

	return accNumber, account, nil
}

func accountExists(accounts []*BankAccount, accNum string) bool {
	for _, account := range accounts {
		if account.accountNumber == accNum {
			return true
		}
	}
	return false
}

func isDigitsOnly(accountNumber string) bool {
	if len(accountNumber) == 0 {
		return false
	}

	for _, digit := range accountNumber {
		if !unicode.IsDigit(digit) {
			return false
		}
	}

	return true
}

func isValidName(name string) bool {
	name = strings.TrimSpace(name)
	if strings.HasPrefix(name, "-") || strings.HasSuffix(name, "-") {
		return false
	}

	if len(name) == 0 {
		return false
	}

	for _, letter := range name {
		if !unicode.IsLetter(letter) && !unicode.IsSpace(letter) && letter != '-' {
			return false
		}
	}

	return true
}

func formatName(name string) string {
	name = strings.Join(strings.Fields(name), " ")

	var result strings.Builder
	capitaliseNext := true

	for _, letter := range name {
		if capitaliseNext && unicode.IsLetter(letter) {
			result.WriteRune(unicode.ToUpper(letter))
			capitaliseNext = false
		} else {
			result.WriteRune(unicode.ToLower(letter))
		}

		if unicode.IsSpace(letter) || letter == '-' {
			capitaliseNext = true
		}
	}

	return result.String()
}

func createAccount(accounts []*BankAccount, scanner *bufio.Scanner) (*BankAccount, error) {
	fmt.Println("==============================================")
	fmt.Println("WELCOME TO GOLANG BANK! KINDLY FILL THIS FORM.")
	fmt.Println("==============================================")

	newAccount := BankAccount{}

	for {
		accNumber, err := readString(scanner, "Enter a new account number (must be 10 digits): ")
		if err != nil {
			return nil, fmt.Errorf("reading account number: %w", err)
		}

		if len(accNumber) != 10 {
			fmt.Println("Error: account length must be exactly 10 digits")
			continue
		}

		if !isDigitsOnly(accNumber) {
			fmt.Println("Error: account number must contain only numbers")
			continue
		}

		if accountExists(accounts, accNumber) {
			fmt.Printf("Error: account %s already exists. Please try another account number.\n", accNumber)
			continue
		}

		newAccount.accountNumber = accNumber
		break
	}

	for {
		ownerName, err := readString(scanner, "Enter your name: ")
		if err != nil {
			return nil, err
		}

		if !isValidName(ownerName) {
			fmt.Println("Error: account owner name must contain only letters")
			continue
		}

		ownerName = formatName(ownerName)

		newAccount.owner = ownerName
		break
	}
	
	newAccount.balance = 0
	newAccount.interestRate = 0.02

	return &newAccount, nil
}

func transferMoney(accounts []*BankAccount, scanner *bufio.Scanner) (float64, float64, error) {
	var sender, recipient *BankAccount
	var err error

	for {
		_, sender, err = bankVerify(accounts, scanner, "Enter sender account number: ")
		if err != nil {
			if errors.Is(err, io.EOF) {
				return 0, 0, err
			}
			fmt.Printf("Error: %s\n", err)
			continue
		}
		break
	}

	for {
		_, recipient, err = bankVerify(accounts, scanner, "Enter recipient account number: ")
		if err != nil {
			if errors.Is(err, io.EOF) {
				return 0, 0, err
			}
			fmt.Printf("Error: %s\n", err)
			continue
		}

		if recipient.accountNumber == sender.accountNumber {
			fmt.Printf("Error: beneficiary account is the same as the sender's account\n")
			continue
		}
		break
	}

	transferAmount, err := readFloat(scanner, "Enter transfer amount: ", 0)
	if err != nil {
		return 0, 0, fmt.Errorf("reading transfer amount: %w", err)
	}

	// withdrawal 
	if _, err = sender.Withdraw(transferAmount); err != nil {
		return sender.balance, recipient.balance, fmt.Errorf("%w", err)
	} else {
		// deposit
		if _, err = recipient.Deposit(transferAmount); err != nil {
			if _, refundErr := sender.Deposit(transferAmount); refundErr != nil {
				return 0, 0, fmt.Errorf("transfer failed (%w) and refund also failed (%w)", err, refundErr)
			}
			return 0, 0, fmt.Errorf("transfer failed (sender refunded): %w", err)
		}
	}

	return sender.balance, recipient.balance, nil
}

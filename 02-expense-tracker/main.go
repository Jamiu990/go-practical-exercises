package main

import (
	"errors"
	"fmt"
	"strings"
)

type Expense struct {
	Description string
	Category    string
	Amount      float64
}

func main() {

	expenses := []Expense{
		{
			Description: "Lunch",
			Category:    "Food",
			Amount:      2500,
		},
		{
			Description: "Transport",
			Category:    "Transportation",
			Amount:      1500,
		},
		{
			Description: "Electricity",
			Category:    "Utilities",
			Amount:      5000,
		},
		{
			Description: "Internet",
			Category:    "Utilities",
			Amount:      3000,
		},
		{
			Description: "Groceries",
			Category:    "Food",
			Amount:      7000,
		},
		{
			Description: "Water",
			Category:    "Utilities",
			Amount:      5200,
		},
		{
			Description: "Cowrywise",
			Category:    "Savings",
			Amount:      100000,
		},
		{
			Description: "Outing",
			Category:    "Fun",
			Amount:      10000,
		},
	}

	expMap := make(map[string]float64)

	for _, expense := range expenses {
		expMap[expense.Category] += expense.Amount
	}

	for key, values := range expMap {
		fmt.Printf("%s: %v", key, values)
		fmt.Println("")
	}

	totalExp := totalExp(expenses)
	fmt.Println("Total Expenditure: ", totalExp)

	cateName := "Food"
	eachCat, err := categoryExp(expenses, cateName)

	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("Total %s expenditure: %v \n", cateName, eachCat)

	expTrs, name, err := expensiveTr(expenses)
	fmt.Printf("The most expensive transaction is %s with amount %v", name, expTrs)
	fmt.Println("")

	parCat := parCategory(expenses, "Food")
	fmt.Println("All expenses under Food are:", parCat)

	fmt.Println("################ Filtering Expenses ################")
	utililtiesExp := filterExpenses(expenses, isUtilities)
	fmt.Println("This are the expenses under Utilities:", utililtiesExp)

	aboveFiveK := filterExpenses(expenses, above5k)
	fmt.Println("These expenses are above 5k:", aboveFiveK)
	fmt.Println("################ Filtering Expenses ################")

	limit6K := filterExpenses(expenses, spendingLimit(6000))
	limit10K := filterExpenses(expenses, spendingLimit(10000))
	fmt.Println("Expenses above 6k:", limit6K)
	fmt.Println("Expenses above 10k:", limit10K)
}

func totalExp(expenses []Expense) float64 {
	var totalExpenditure float64

	for _, expense := range expenses {
		totalExpenditure += expense.Amount
	}

	return totalExpenditure
}

func categoryExp(expenses []Expense, category string) (float64, error) {
	var categoryExpenditure float64
	var catExist bool

	strings.TrimSpace(category)
	if category == "" {
		return 0, errors.New("Enter the appropriate category")
	}

	for _, currentCategory := range expenses {
		if category == currentCategory.Category {
			categoryExpenditure += currentCategory.Amount
			catExist = true
		}
	}

	if catExist == false {
		return 0, errors.New("Category doesn't exist")
	}

	return categoryExpenditure, nil
}

func expensiveTr(expenses []Expense) (float64, string, error) {
	var expTrs float64
	var expName string

	if expenses == nil {
		return 0, "Empty", errors.New("Expenses slice is empty")
	}

	for _, expensive := range expenses {
		if expensive.Amount > expTrs {
			expTrs = expensive.Amount
			expName = expensive.Description
		}
	}

	return expTrs, expName, nil
}

func parCategory(expenses []Expense, category string) []Expense {
	var parExp []Expense
	for _, expense := range expenses {
		if category == expense.Category {
			parExp = append(parExp, expense)
		}
	}
	return parExp
}

func filterExpenses(expenses []Expense, filterFunc func(Expense) bool) []Expense {
	var filteredExpense []Expense

	for _, expense := range expenses {
		if filterFunc(expense) {
			filteredExpense = append(filteredExpense, expense)
		}
	}

	return filteredExpense
}

func isUtilities(expense Expense) bool {
	return expense.Category == "Utilities"
}

func above5k(expense Expense) bool {
	return expense.Amount > 5000
}

func spendingLimit(limit float64) func(Expense) bool {
	return func(expense Expense) bool {
		return expense.Amount > limit
	}
}

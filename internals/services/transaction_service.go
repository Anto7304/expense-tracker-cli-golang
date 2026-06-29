package services

import (
	"expensetracker/internals/model"
	"expensetracker/internals/storage"
	"fmt"
	"strings"
	"time"
)

func AddExpense(amount float64, category, description, date string) {

	if date == "" {
		date = time.Now().Format("2006-01-02")
	}
	expense := model.Transaction{
		Type:        "Expense",
		Amount:      amount,
		Category:    category,
		Description: description,
		Date:        date,
		CreatedAt:   time.Now(),
	}

	storage.AddTransaction(expense)
	//saveTransaction()
	fmt.Printf("%s of amount %.2f in category %s added.", expense.Type, amount, category)
}

func AddIncome(amount float64, category, description, date string) {
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}

	income := model.Transaction{
		Type:        "Income",
		Amount:      amount,
		Category:    category,
		Description: description,
		Date:        date,
		CreatedAt:   time.Now(),
	}

	storage.AddTransaction(income)
	fmt.Printf("%s of amount %.2f in category %s  added", income.Type, amount, category)
}

func ListTransaction() {
	trans := storage.GetAllTransaction()

	if len(trans) == 0 {
		fmt.Println("No transaction found")
		return
	}

	fmt.Printf("These are the transactions\n\n")

	fmt.Printf(strings.Repeat("*", 50))

	fmt.Printf("\n%-5s %-10s %-12s %-15s %-10s %-20s  \n", "ID", "Date", "Type", "Category", "Amount", "Description")

	var totalIncome, totalExpense, balance float64
	for _, v := range trans {
		symbol := ""
		if v.Type == "Income" {
			symbol = "+"
			totalIncome += v.Amount
		} else {
			symbol = "-"
			totalExpense += v.Amount
		}

		//truncate the
		desc := v.Description
		if len(desc) > 18 {
			desc = desc[:15] + "...."

		}

		fmt.Printf("%-5d %-10s %-12s %-15s %s%+8.2f %-7s\n", v.ID, v.Date, v.Type, v.Category, symbol, v.Amount, desc)
	}
	balance = totalIncome - totalExpense  
	fmt.Printf(strings.Repeat("*", 50))
	fmt.Printf("\nTotal income = %.2f \n", totalIncome)
	fmt.Printf("Total Expenses = %.2f \n", totalExpense)
	fmt.Printf("Total Balance = %.2f\n", balance)

}

package services

import (
	"expensetracker/internals/storage"
	"fmt"
	"sort"
	"strings"
	"time"
)

func CategorySummary() {
	transaction := storage.GetAllTransaction()
	categoryTotals := make(map[string]float64)

	var totalSpent float64

	//filtering the expenses
	for _, t := range transaction {
		if t.Type == "Expense" {
			categoryTotals[t.Category] += t.Amount //total per category
			totalSpent += t.Amount                 //the total spent in expenses
		}
	}

	if len(categoryTotals) == 0 {
		fmt.Println("No expenses found")
		return
	}

	//convert the map to slice
	type CategoryStat struct {
		Name       string
		Total      float64
		Percentage float64
	}

	var stats []CategoryStat

	for name, total := range categoryTotals {
		stats = append(stats, CategoryStat{
			Name:       name,
			Total:      total,
			Percentage: (total / totalSpent) * 100,
		})
	}

	//sort by total
	sort.Slice(stats, func(i, j int) bool {
		return stats[i].Total > stats[j].Total
	})

	fmt.Println("\n Spending By Category")
	fmt.Println(strings.Repeat("=", 50))
	fmt.Printf("%-20s %12s %10s\n", "Categoruy", "Amount", "%")
	fmt.Println(strings.Repeat("-", 50))

	for _, s := range stats {
		fmt.Printf("%-20s %12.2f %9.1f%%\n ", s.Name, s.Total, s.Percentage)
	}
	fmt.Println(strings.Repeat("=", 50))
	fmt.Printf("%-20s %12.2f\n", "Total", totalSpent)
}

// for helper function for parsing month and extract it
func parseMonth(month string) (int, time.Month, error) {
	//for YYYY-MM-DD
	t, err := time.Parse("2006-01-02", month)
	if err == nil {
		return t.Year(), t.Month(), nil
	}

	t, err = time.Parse("2006-01", month)

	if err == nil {
		return t.Year(), t.Month(), nil
	}

	return 0, 0, fmt.Errorf("Invalid month format: %s(use YYYY-MM-DD or YYYY-MM)", month)

}

func MonthlySummary(month string) {
	if month == "" {
		month = time.Now().Format("2006-01")

	}

	//parse month

	year, m, err := parseMonth(month)

	if err != nil {
		fmt.Println("Invalid month format. Use YYYY-MM-DD or YYYY-MM")
		return
	}

	transaction := storage.GetAllTransaction()
	var totalIncome, totalExpenses float64
	var count int
	categoryTotals := make(map[string]float64)

	for _, t := range transaction {
		tDate, err := time.Parse("2006-01-02", t.Date)
		if err != nil {
			continue
		}

		if tDate.Year() == year && tDate.Month() == m {
			count++
			if t.Type == "Income" {
				totalIncome += t.Amount

			} else {
				totalExpenses += t.Amount
				categoryTotals[t.Category] += t.Amount
			}
		}
	}

	//find top category
	var topCategory string
	var topAmount float64

	for name, total := range categoryTotals {
		if total > topAmount {
			topAmount = total
			topCategory = name
		}
	}

	// Print report
	fmt.Printf("\n📊 Monthly Summary: %s\n", month)
	fmt.Println(strings.Repeat("=", 40))
	fmt.Printf("💰 Total Income:    %12.2f\n", totalIncome)
	fmt.Printf("💸 Total Expenses:  %12.2f\n", totalExpenses)
	fmt.Printf("📊 Balance:         %12.2f\n", totalIncome-totalExpenses)
	fmt.Printf("📈 Transactions:    %12d\n", count)
	if topCategory != "" {
		fmt.Printf("🏆 Top Category:    %12s (%.2f)\n", topCategory, topAmount)
	}
}

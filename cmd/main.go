package main

import (
	"expensetracker/internals/services"
	"expensetracker/internals/storage"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	storage.LoadTransaction()

	if len(os.Args) < 2 {
		fmt.Println("now commands provided")
		showHelp()
		return
	}

	commands := os.Args[1]

	switch commands {
	case "add-expense":
		amount := getFlagValue("-amount")
		category := getFlagValue("-category")
		description := getFlagValue("-description")
		date := getFlagValue("-date")

		if amount == "" || category == "" {
			fmt.Println("Usage: add-expense -amount <amount> -category <category> [-description <description>] [-date YYYY-MM-DD]")
			return
		}
		amountFloat, _ := strconv.ParseFloat(amount, 64)
		services.AddExpense(amountFloat, category, description, date)

	case "add-income":
		amount := getFlagValue("-amount")
		category := getFlagValue("-category")
		description := getFlagValue("-description")
		date := getFlagValue("-date")

		if amount == "" || category == "" {
			fmt.Println("Usage: add-expense -amount <amount> -category <category> [-description <description>] [-date YYYY-MM-DD]")
			return
		}

		amountFloat, _ := strconv.ParseFloat(amount, 64)
		services.AddIncome(amountFloat, category, description, date)

	case "list":
		services.ListTransaction()

	case "delete":
		if len(os.Args) < 3 {
			fmt.Println("Usage: Delete <id>")
			return
		}

		id, _ := strconv.Atoi(os.Args[2])

		err := storage.DeleteTransaction(id)
		if err != nil {
			fmt.Printf("%s", err)
			return
		} else {
			fmt.Printf("Transaction %d deleted\n", id)
		}

	case "help":
		showHelp()

	case "summaryByCategory":
		services.CategorySummary()
	case "summaryByMonth":
		month := getFlagValue("-month")
		services.MonthlySummary(month)

	default:
		fmt.Printf("Unknown commands: %s ", commands)
		showHelp()
	}

}
func showHelp() {
	fmt.Println("EXPENSE TRACKER CLI")
	fmt.Println(strings.Repeat("=", 40))
	fmt.Println("\n Commands: ")
	fmt.Println("   add-expense -amount 500 -category food -desc 'lunch' -date 2006-01-02")
	fmt.Println("  add-income -amount 500 -category salary -desc 'Monthly' -date 2006-01-02")
	fmt.Println("  list")
	fmt.Println("  delete <id>")
	fmt.Println("  help")
}

func getFlagValue(flag string) string {
	for i, arg := range os.Args {
		if arg == flag && i+1 < len(os.Args) {
			return os.Args[i+1]
		}

	}
	return ""
}

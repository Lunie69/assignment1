package bank

import "fmt"

type BankAccount struct {
	AccountNumber string
	Holder        string
	Balance       float64
	Transactions  []string
}

func NewBankAccount(number string, holder string) *BankAccount {
	return &BankAccount{
		AccountNumber: number,
		Holder:        holder,
		Balance:       0,
		Transactions:  []string{},
	}
}

func (a *BankAccount) Deposit(amount float64) bool {
	if amount <= 0 {
		return false
	}

	a.Balance += amount
	transaction := fmt.Sprintf("Deposited: %.2f", amount)
	a.Transactions = append(a.Transactions, transaction)

	return true
}

func (a *BankAccount) Withdraw(amount float64) bool {
	if amount <= 0 || amount > a.Balance {
		return false
	}

	a.Balance -= amount
	transaction := fmt.Sprintf("Withdrawn: %.2f", amount)
	a.Transactions = append(a.Transactions, transaction)

	return true
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}

func (a *BankAccount) GetTransactions() []string {
	return a.Transactions
}

func RunMenu() {
	var number string
	var holder string

	fmt.Print("Enter account number: ")
	fmt.Scanln(&number)
	fmt.Print("Enter account holder: ")
	fmt.Scanln(&holder)

	account := NewBankAccount(number, holder)

	for {
		fmt.Println("\n 67 Bank Menu 67")
		fmt.Println("1. Deposit")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Balance")
		fmt.Println("4. Transaction history")
		fmt.Println("0. Back to main menu")

		var choice string
		fmt.Print("Choose: ")
		fmt.Scanln(&choice)

		switch choice {
		case "1":
			var amount float64
			fmt.Print("Enter amount: ")
			fmt.Scanln(&amount)

			if account.Deposit(amount) {
				fmt.Println("Deposit successful")
			} else {
				fmt.Println("Invalid amount")
			}

		case "2":
			var amount float64
			fmt.Print("Enter amount: ")
			fmt.Scanln(&amount)

			if account.Withdraw(amount) {
				fmt.Println("Withdrawal successful")
			} else {
				fmt.Println("Invalid amount")
			}

		case "3":
			fmt.Printf("Current balance: %.2f\n", account.GetBalance())

		case "4":
			transactions := account.GetTransactions()

			if len(transactions) == 0 {
				fmt.Println("No transactions yet")
			} else {
				fmt.Println("\n Transaction History")

				for _, transaction := range transactions {
					fmt.Println(transaction)
				}
			}

		case "0":
			return

		default:
			fmt.Println("Invalid option")
		}
	}
}

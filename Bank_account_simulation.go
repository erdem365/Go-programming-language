
package main

import "fmt"

func CheckBalance(balance float64) {
    fmt.Printf("Current Balance: %.2f TL\n", balance)
}

func Deposit(balance *float64, amount float64) {
    if amount <= 0 {
        fmt.Println("Invalid amount!")
        return
    }

    *balance += amount
    fmt.Printf("Deposited: %.2f TL\n", amount)
}

func Withdraw(balance *float64, amount float64) {
    if amount <= 0 {
        fmt.Println("Invalid amount!")
        return
    }

    if amount > *balance {
        fmt.Println("Insufficient balance!")
        return
    }

    *balance -= amount
    fmt.Printf("Withdrawn: %.2f TL\n", amount)
}

func main() {
    balance := 1000.0

    for {
        fmt.Println("\n===== BANK SYSTEM =====")
        fmt.Println("1. Check Balance")
        fmt.Println("2. Deposit Money")
        fmt.Println("3. Withdraw Money")
        fmt.Println("4. Exit")

        var choice int
        fmt.Print("Choose an option: ")
        fmt.Scan(&choice)

        switch choice {
        case 1:
            CheckBalance(balance)

        case 2:
            var amount float64
            fmt.Print("Amount: ")
            fmt.Scan(&amount)
            Deposit(&balance, amount)

        case 3:
            var amount float64
            fmt.Print("Amount: ")
            fmt.Scan(&amount)
            Withdraw(&balance, amount)

        case 4:
            fmt.Println("Thank you for using our bank system!")
            return

        default:
            fmt.Println("Invalid option!")
        }
    }
}
  

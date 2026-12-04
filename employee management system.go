
package main

import "fmt"

type Employee struct {
    ID         int
    Name       string
    Department string
    Salary     float64
}

func addEmployee(employees *[]Employee) {
    var e Employee

    fmt.Print("ID: ")
    fmt.Scan(&e.ID)

    fmt.Print("Name: ")
    fmt.Scan(&e.Name)

    fmt.Print("Department: ")
    fmt.Scan(&e.Department)

    fmt.Print("Salary: ")
    fmt.Scan(&e.Salary)

    *employees = append(*employees, e)
    fmt.Println("Employee added successfully!")
}

func listEmployees(employees []Employee) {
    for _, e := range employees {
        fmt.Printf(
            "ID: %d | Name: %s | Department: %s | Salary: %.2f TL\n",
            e.ID, e.Name, e.Department, e.Salary,
        )
    }
}

func averageSalary(employees []Employee) {
    if len(employees) == 0 {
        fmt.Println("No employees found.")
        return
    }

    var total float64

    for _, e := range employees {
        total += e.Salary
    }

    fmt.Printf("Average Salary: %.2f TL\n",
        total/float64(len(employees)))
}

func highestPaid(employees []Employee) {
    if len(employees) == 0 {
        fmt.Println("No employees found.")
        return
    }

    highest := employees[0]

    for _, e := range employees {
        if e.Salary > highest.Salary {
            highest = e
        }
    }

    fmt.Printf("Highest Paid: %s - %.2f TL\n",
        highest.Name, highest.Salary)
}

func searchEmployee(employees []Employee) {
    var id int
    fmt.Print("Enter employee ID: ")
    fmt.Scan(&id)

    for _, e := range employees {
        if e.ID == id {
            fmt.Printf("Found: %s, %.2f TL\n",
                e.Name, e.Salary)
            return
        }
    }

    fmt.Println("Employee not found.")
}

func deleteEmployee(employees *[]Employee) {
    var id int
    fmt.Print("Enter employee ID: ")
    fmt.Scan(&id)

    for i, e := range *employees {
        if e.ID == id {
            *employees = append(
                (*employees)[:i],
                (*employees)[i+1:]...,
            )
            fmt.Println("Employee deleted.")
            return
        }
    }

    fmt.Println("Employee not found.")
}

func main() {
    employees := []Employee{}

    for {
        fmt.Println("\n===== EMPLOYEE MANAGEMENT =====")
        fmt.Println("1. Add Employee")
        fmt.Println("2. List Employees")
        fmt.Println("3. Search Employee")
        fmt.Println("4. Delete Employee")
        fmt.Println("5. Average Salary")
        fmt.Println("6. Highest Paid Employee")
        fmt.Println("7. Exit")

        var choice int
        fmt.Print("Choose: ")
        fmt.Scan(&choice)

        switch choice {
        case 1:
            addEmployee(&employees)
        case 2:
            listEmployees(employees)
        case 3:
            searchEmployee(employees)
        case 4:
            deleteEmployee(&employees)
        case 5:
            averageSalary(employees)
        case 6:
            highestPaid(employees)
        case 7:
            fmt.Println("Goodbye!")
            return
        default:
            fmt.Println("Invalid choice!")
        }
    }
}
  

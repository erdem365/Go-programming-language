
package main

import "fmt"

func main() {
    var name string
    var exam1, exam2, exam3 float64

    fmt.Print("Student Name: ")
    fmt.Scan(&name)

    fmt.Print("First Exam: ")
    fmt.Scan(&exam1)

    fmt.Print("Second Exam: ")
    fmt.Scan(&exam2)

    fmt.Print("Third Exam: ")
    fmt.Scan(&exam3)

    average := (exam1 + exam2 + exam3) / 3

    fmt.Println("\n----- STUDENT REPORT -----")
    fmt.Println("Name:", name)
    fmt.Printf("Average: %.2f\n", average)

    if average >= 50 {
        fmt.Println("Status: Passed")
    } else {
        fmt.Println("Status: Failed")
    }

    if average > 85 {
        fmt.Println("Excellent Student!")
    }
}
  

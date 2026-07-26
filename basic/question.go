package main

import "fmt"

func main() {
        // Declare and initialize variables for the first product
        var productName1 string = "Laptop"
        var productPrice1 float64 = 999.99
        var productQuantity1 int = 2
        var isInStock1 bool = true

        // Calculate total cost for the first product
        totalCost1 := productPrice1 * float64(productQuantity1)

        // Print details of the first product
        fmt.Printf("Product Name: %s\n", productName1)
        fmt.Printf("Price: %.2f\n", productPrice1)
        fmt.Printf("Quantity: %d\n", productQuantity1)
        fmt.Printf("In Stock: %t\n", isInStock1)

        if isInStock1 {
                fmt.Printf("Total Cost: %.2f\n\n", totalCost1)
        } else {
                fmt.Println("The item is unavailable.\n")
        }

        // Declare and initialize variables for the second product
        var productName2 string = "Headphones"
        var productPrice2 float64 = 199.99
        var productQuantity2 int = 0
        var isInStock2 bool = false

        // Calculate total cost for the second product
        totalCost2 := productPrice2 * float64(productQuantity2)

        // Print details of the second product
        fmt.Printf("Product Name: %s\n", productName2)
        fmt.Printf("Price: %.2f\n", productPrice2)
        fmt.Printf("Quantity: %d\n", productQuantity2)
        fmt.Printf("In Stock: %t\n", isInStock2)

        if isInStock2 {
                fmt.Printf("Total Cost: %.2f\n", totalCost2)
        } else {
                fmt.Println("The item is unavailable.")
        }
}
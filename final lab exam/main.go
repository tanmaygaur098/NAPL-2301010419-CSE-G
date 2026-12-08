package main

import "fmt"

type Book struct {
	Title  string
	Price  float64
	Copies int
}

func (b Book) TotalValue() float64 {
	return b.Price * float64(b.Copies)
}

func (b *Book) ApplyDiscount(percent float64) {
	discountFactor := 1.0 - (percent / 100.0)
	b.Price *= discountFactor
}

func printBookSummary(label string, b Book) {
	fmt.Printf("[%s] %s | Price: %.2f | Copies: %d | Total Value: %.2f\n",
		label, b.Title, b.Price, b.Copies, b.TotalValue())
}

func main() {
	b1 := Book{
		Title:  "Concurrency in Action",
		Price:  650.0,
		Copies: 4,
	}

	b2 := Book{
		Title:  "Clean Architecture",
		Price:  900.0,
		Copies: 2,
	}

	printBookSummary("Before Discount", b1)
	printBookSummary("Before Discount", b2)

	b1.ApplyDiscount(10)

	printBookSummary("After 10% Discount", b1)
}

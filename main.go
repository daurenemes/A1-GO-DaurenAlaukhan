package main

import (
	"fmt"

	"example.com/assignment1/catalog"
)

func describe(f catalog.Finder, id int) string {
	b, ok := f.Lookup(id)
	if !ok {
		return fmt.Sprintf("%d MISSING", id)
	}
	if b.LoanDays == 0 {
		return fmt.Sprintf("%d %s AVAILABLE", b.ID, b.Title)
	}
	return fmt.Sprintf("%d %s LOAN %d", b.ID, b.Title, b.LoanDays)
}

func printSummary(c *catalog.Catalog) {
	books := c.Books()
	available, onLoan := 0, 0
	for _, b := range books {
		if b.LoanDays == 0 {
			available++
		} else {
			onLoan++
		}
	}
	fmt.Printf("TOTAL %d AVAILABLE %d ON_LOAN %d\n", len(books), available, onLoan)
}

func main() {
	var c catalog.Catalog
	defer fmt.Println("CLOSED")
	defer printSummary(&c)

	fmt.Println("ADD 42", c.Add(42, "Dune"))
	fmt.Println("ADD 7", c.Add(7, "Solaris"))
	fmt.Println("ADD 42", c.Add(42, "Other"))
	fmt.Println("ADD 0", c.Add(0, "Dune"))
	fmt.Println("BORROW 42 14", c.Borrow(42, 14))
	fmt.Println("BORROW 42 7", c.Borrow(42, 7))
	fmt.Println("BORROW 7 0", c.Borrow(7, 0))
	fmt.Println("BORROW 99 10", c.Borrow(99, 10))
	fmt.Println("BORROW 7 30", c.Borrow(7, 30))
	fmt.Println("RETURN 42", c.Return(42))
	for _, id := range []int{42, 7, 0, 99} {
		fmt.Println(describe(&c, id))
	}
}

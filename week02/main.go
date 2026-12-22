package main

import (
	"errors"
	"fmt"

	"catalogapp/catalog"
)

func show(f catalog.Finder, id int) {
	book, err := f.FindByID(id)

	if err != nil {
		if errors.Is(err, catalog.ErrNotFound) {
			fmt.Println("not found:", id)
			return
		}

		fmt.Println("error:", err)
		return
	}

	fmt.Println("found:", book)
}

func main() {
	c := catalog.New()

	// Add books
	c.Add(catalog.Book{
		ID:     1,
		Title:  "Learning Go",
		Author: "Jon Bodner",
		Year:   2024,
	})

	c.Add(catalog.Book{
		ID:     2,
		Title:  "Let's Go",
		Author: "Alex Edwards",
		Year:   2022,
	})

	// Try to add a duplicate
	err := c.Add(catalog.Book{
		ID:     1,
		Title:  "Duplicate",
		Author: "Unknown",
		Year:   2025,
	})

	if errors.Is(err, catalog.ErrDuplicateID) {
		fmt.Println("duplicate ID rejected")
	}

	// Show catalog
	fmt.Println("Total books:", c.Len())
	fmt.Println("All books:")

	for _, book := range c.All() {
		fmt.Println(book)
	}

	// Find books
	show(c, 2)
	show(c, 42)

	// Run exercises
	fmt.Println("\n===== PRACTICAL EXERCISES =====")
	basicB1()
	basicB2()
	basicB3()
	basicB4()
	fmt.Println("\n===== INTERMEDIATE =====")
	intermediateI1()
	intermediateI2()
	intermediateI3()
	intermediateI4()
}

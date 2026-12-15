package main

import (
	"errors"
	"fmt"

	"catalogapp/catalog"
)

func show(f catalog.Finder, id int) {
	b, err := f.FindByID(id)

	if errors.Is(err, catalog.ErrNotFound) {
		fmt.Println("not found:", id)
		return
	}

	if err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Println("found:", b)
}

func main() {
	c := catalog.New()

	c.Add(catalog.Book{
		ID: 1, Title: "Learning Go",
		Author: "Jon Bodner", Year: 2024,
	})

	c.Add(catalog.Book{
		ID: 2, Title: "Let's Go",
		Author: "Alex Edwards", Year: 2022,
	})

	err := c.Add(catalog.Book{
		ID: 1, Title: "Another Book",
		Author: "Nobody", Year: 2025,
	})

	if errors.Is(err, catalog.ErrDuplicateID) {
		fmt.Println("duplicate ID rejected")
	}

	fmt.Println("Total books:", c.Len())

	fmt.Println("All books:")

	for _, book := range c.All() {
		fmt.Println(book)
	}

	show(c, 2)
	show(c, 42)
}

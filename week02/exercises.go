package main

import (
	"catalogapp/catalog"
	"fmt"
)

// B1: Struct
func basicB1() {
	member1 := Member{
		ID:    1,
		Name:  "Aigerim",
		Email: "aigerim@example.com",
	}

	var member2 Member
	member2.ID = 2
	member2.Name = "Daniyar"
	member2.Email = "daniyar@example.com"

	fmt.Println("B1: Struct")
	fmt.Printf("%+v\n", member1)
	fmt.Printf("%+v\n", member2)
}

// B2: Slice length and capacity
func basicB2() {
	s := make([]int, 0, 3)
	s = append(s, 1, 2)
	t := append(s, 3)
	u := append(t, 4)

	fmt.Println("\nB2: Slice length and capacity")
	fmt.Println("s:", len(s), cap(s))
	fmt.Println("t:", len(t), cap(t))
	fmt.Println("u:", len(u), cap(u))
}

// Member structure
type Member struct {
	ID    int
	Name  string
	Email string
}

// B3: Missing or zero?
func basicB3() {
	scores := map[string]int{
		"aigerim": 0,
		"daniyar": 85,
	}

	fmt.Println("\nB3: Missing or zero?")

	for _, name := range []string{"aigerim", "daniyar", "timur"} {
		score, ok := scores[name]

		if !ok {
			fmt.Println(name, "- no such student")
		} else if score == 0 {
			fmt.Println(name, "- score 0 (present)")
		} else {
			fmt.Println(name, "- score", score)
		}
	}
}

// B4: Count books by year
func basicB4() {
	books := []catalog.Book{
		{ID: 1, Title: "Learning Go", Author: "Jon Bodner", Year: 2024},
		{ID: 2, Title: "Let's Go", Author: "Alex Edwards", Year: 2022},
		{ID: 3, Title: "Go in Action", Author: "William Kennedy", Year: 2022},
		{ID: 4, Title: "The Go Programming Language", Author: "Alan Donovan", Year: 2015},
		{ID: 5, Title: "Go Web Programming", Author: "Sau Sheong Chang", Year: 2022},
	}

	countByYear := make(map[int]int)

	for _, book := range books {
		countByYear[book.Year]++
	}

	fmt.Println("\nB4: Count books by year")

	for year, count := range countByYear {
		fmt.Println(year, "-", count, "books")
	}

	fmt.Println("Books from 2022:", countByYear[2022])
}

// I1: Fix the receiver bug

type Shelf struct {
	titles []string
}

func (s *Shelf) Add(t string) {
	s.titles = append(s.titles, t)
}

func intermediateI1() {
	sh := Shelf{}

	sh.Add("Go")

	fmt.Println("\nI1: Fix the receiver bug")
	fmt.Println("Number of titles:", len(sh.titles))
	fmt.Println("Titles:", sh.titles)
}

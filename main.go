package main

import (
	"encoding/json"
	"fmt"
	"log"
)

type Author struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

type Book struct {
	Title  string  `json:"title"`
	Author Author  `json:"author"`
	Price  float64 `json:"price"`
	ISBN   string  `json:"isbn"`
}

func (b Book) PrintInfo() {
	fmt.Printf("Title: %s\nAuthor: %s %s\nPrice: %.2f\nISBN: %s\n",
		b.Title, b.Author.FirstName, b.Author.LastName, b.Price, b.ISBN)
}

func (b *Book) ApplyDiscount(percent float64) {
	b.Price = b.Price * (1 - percent/100)
}

func main() {
	book := Book{
		Title: "A Brief History of Time",
		Author: Author{
			FirstName: "Stephen",
			LastName:  "Hawking",
		},
		Price: 29.99,
		ISBN:  "978-0553380163",
	}

	book.ApplyDiscount(10)

	jsonData, err := json.MarshalIndent(book, "", "  ")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("JSON output:")
	fmt.Println(string(jsonData))

	jsonInput := `{
        "title": "The Universe in a Nutshell",
        "author": {"first_name": "Stephen", "last_name": "Hawking"},
        "price": 35.00,
        "isbn": "978-0553802023"
    }`

	var book2 Book
	err = json.Unmarshal([]byte(jsonInput), &book2)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\nDeserialized Book:")
	book2.PrintInfo()
}

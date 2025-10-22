package main

import (
	"testing"
)

func TestApplyDiscount(t *testing.T) {
	book := Book{
		Title: "Краткая история времени",
		Author: Author{
			FirstName: "Стивен",
			LastName:  "Хокинг",
		},
		Price: 100.0,
		ISBN:  "978-0553380163",
	}

	book.ApplyDiscount(10)
	expectedPrice := 90.0
	if book.Price != expectedPrice {
		t.Errorf("Ожидаемая цена %.2f, получено %.2f", expectedPrice, book.Price)
	}

	book.Price = 100.0
	book.ApplyDiscount(-10)
	expectedPrice = 110.0
	if book.Price != expectedPrice {
		t.Errorf("Ожидаемая цена %.2f для отрицательной скидки, получено %.2f", expectedPrice, book.Price)
	}

	book.Price = 100.0
	book.ApplyDiscount(150)
	expectedPrice = -50.0
	if book.Price != expectedPrice {
		t.Errorf("Ожидаемая цена %.2f для скидки 150%%, получено %.2f", expectedPrice, book.Price)
	}
}

package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Transaction struct {
	ID       int     `json:"id"`
	Amount   float64 `json:"amount"`
	Category string  `json:"category"`
}

var transactions = []Transaction{
	{ID: 1, Amount: 150.50, Category: "Продукты"},
	{ID: 2, Amount: 500.00, Category: "Такси"},
}

func getTransactionsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(transactions)

}

func main() {
	http.HandleFunc("/transactions", getTransactionsHandler)

	fmt.Println("Сервер запущен на http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("Ошибка запуска сервера:", err)
	}
}

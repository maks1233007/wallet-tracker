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

func pingHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Wallet Tracker is alive!")
}
func getTransactionHandler(w http.ResponseWriter, r *http.Request) {
	tx := Transaction{ID: 1, Amount: 150.50, Category: "Продукты"}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tx)
}

func main() {
	http.HandleFunc("/ping", pingHandler)
	http.HandleFunc("/transaction", getTransactionHandler)
	fmt.Println("Сервер запущен на http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Ошибка запуска сервера:", err)
	}
}

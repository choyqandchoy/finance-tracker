package handlers

import (
	"encoding/json"
	"finance-tracker/models"
	"log"
	"net/http"
)

func GetBalanceHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(UserIDKey).(int)
	if !ok {
		http.Error(w, "User not found in context", http.StatusUnauthorized)
		return
	}

	var income, expense float64

	// Сумма доходов
	err := models.DB.QueryRow(`
  SELECT COALESCE(SUM(amount), 0) 
  FROM transactions t
  JOIN categories c ON t.category_id = c.id
  WHERE t.user_id = $1 AND c.type = 'income'
 `, userID).Scan(&income)
	if err != nil {
		log.Printf("❌ Error fetching income: %v", err)
		http.Error(w, "SQL error (income): "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Сумма расходов
	err = models.DB.QueryRow(`
  SELECT COALESCE(SUM(amount), 0) 
  FROM transactions t
  JOIN categories c ON t.category_id = c.id
  WHERE t.user_id = $1 AND c.type = 'expense'
 `, userID).Scan(&expense)
	if err != nil {
		log.Printf("❌ Error fetching expense: %v", err)
		http.Error(w, "SQL error (expense): "+err.Error(), http.StatusInternalServerError)
		return
	}

	balance := income - expense

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]float64{
		"income":  income,
		"expense": expense,
		"balance": balance,
	})
}

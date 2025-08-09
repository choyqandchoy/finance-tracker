package main

import (
	"finance-tracker/handlers"
	"finance-tracker/models"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	// Подключаемся к базе данных
	err := models.ConnectDB()
	if err != nil {
		log.Fatal("❌ DB connection error:", err)
	}
	log.Println("✅ Connected to DB")

	// Создаем новый роутер
	r := mux.NewRouter()

	// Простой маршрут для проверки статуса сервера
	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("FINANCE-TRACKER is working"))
	})

	// Маршруты регистрации и логина (без авторизации)
	r.HandleFunc("/register", handlers.RegisterHandler).Methods("POST")
	r.HandleFunc("/login", handlers.LoginHandler).Methods("POST")

	// Создаем подроутер, который будет защищен авторизацией
	secured := r.PathPrefix("/").Subrouter()
	secured.Use(handlers.AuthMiddleware)

	// Регистрируем маршруты для транзакций только для авторизованных пользователей
	secured.HandleFunc("/transactions", handlers.GetTransactionsHandler).Methods("GET")
	secured.HandleFunc("/transactions", handlers.CreateTransactionHandler).Methods("POST")
	secured.HandleFunc("/transactions/{id}", handlers.UpdateTransactionHandler).Methods("PUT")
	secured.HandleFunc("/transactions/{id}", handlers.DeleteTransactionHandler).Methods("DELETE")

	secured.HandleFunc("/balance", handlers.GetBalanceHandler).Methods("GET")

	// Запускаем HTTP сервер с основным роутером r
	log.Println("🚀 Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}

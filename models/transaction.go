package models

import (
	"errors"
	"time"
)

var ErrNotFound = errors.New("record not found")

type Transaction struct {
	ID          int       `json:"id"`
	UserID      int       `json:"user_id"`
	CategoryID  int       `json:"category_id"`
	Amount      float64   `json:"amount"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

// Получаем все транзакции пользователя
func GetTransactionsByUserID(userID int) ([]Transaction, error) {
	query := `
  SELECT id, user_id, category_id, amount, description, created_at
  FROM transactions
  WHERE user_id = $1
  ORDER BY created_at DESC
 `
	rows, err := DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transactions []Transaction
	for rows.Next() {
		var t Transaction
		if err := rows.Scan(
			&t.ID, &t.UserID, &t.CategoryID,
			&t.Amount, &t.Description,
			&t.CreatedAt,
		); err != nil {
			return nil, err
		}
		transactions = append(transactions, t)
	}
	return transactions, nil
}

// Создаем новую транзакцию
func CreateTransaction(t *Transaction) error {
	query := `
  INSERT INTO transactions (user_id, category_id, amount, description, created_at)
  VALUES ($1, $2, $3, $4, $5)
  RETURNING id
 `
	return DB.QueryRow(query, t.UserID, t.CategoryID, t.Amount, t.Description, t.CreatedAt).Scan(&t.ID)
}

// Обновляем транзакцию
func UpdateTransaction(t *Transaction) error {
	query := `
  UPDATE transactions
  SET category_id = $1, amount = $2, description = $3
  WHERE id = $4 AND user_id = $5
 `
	res, err := DB.Exec(query, t.CategoryID, t.Amount, t.Description, t.ID, t.UserID)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// Удаляем транзакцию
func DeleteTransaction(id, userID int) error {
	query := `
  DELETE FROM transactions
  WHERE id = $1 AND user_id = $2
 `
	res, err := DB.Exec(query, id, userID)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// Получение баланса пользователя: сумма доходов и расходов
func GetUserBalance(userID int) (income float64, expense float64, err error) {
	query := `
 SELECT
  COALESCE(SUM(CASE WHEN c.type = 'income' THEN t.amount ELSE 0 END), 0),
  COALESCE(SUM(CASE WHEN c.type = 'expense' THEN t.amount ELSE 0 END), 0)
 FROM transactions t
 JOIN categories c ON t.category_id = c.id
 WHERE t.user_id = $1
 `
	err = DB.QueryRow(query, userID).Scan(&income, &expense)
	return
}

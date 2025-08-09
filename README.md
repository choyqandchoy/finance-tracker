# Finance Tracker

A simple personal finance API built with Go and PostgreSQL.

---

## ⚙️ Tech Stack

- Go — main programming language  
- PostgreSQL — database  
- Gorilla Mux — routing  
- JWT — user authentication  
- bcrypt — password hashing  
- Postman — API testing  

---

## 🚀 Getting Started

### 1. Clone the repository

```bash
git clone https://github.com/choyqandchoy/finance-tracker.git
cd finance-tracker
```

### 2. Set up PostgreSQL database

```bash
-- Create user and database
CREATE USER user WITH PASSWORD 'your_password';
CREATE DATABASE finance_tracker;
GRANT ALL PRIVILEGES ON DATABASE finance_tracker TO user;

-- Connect to the database
\c finance_tracker;

-- Create tables
-- (Include your SQL schema here)
```

### 3.Configure environment varible

Set the following environment varible:

```bash
DB_HOST=localhost
DB_PORT=5432
DB_USER=user
DB_PASSWORD=your_password
DB_NAME=finance_tracker
JWT_SECRET=your_jwt_secret
```

### 4. Run the application

```bash
go run main.go
```
## 🧪 API Endpoints

- POST /register — register a new user  
- POST /login — login and get a JWT token  
- GET /transactions — get all user transactions  
- POST /transactions — create a new transaction  
- PUT /transactions/{id} — update a transaction by ID  
- DELETE /transactions/{id} — delete a transaction by ID  
- GET /balance — get current balance (income and expenses sum)

---

## 🧪 Testing with Postman

To easily test the API, import the Postman collection from the Postman folder in the project. This will help you quickly check all endpoints with the required parameters and headers.




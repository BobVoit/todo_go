package storage

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func InitDB() {
	var err error
	DB, err = sql.Open("sqlite", "file:todo.db")
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}

	// Создаем таблицу задач, если её нет
	createTableTasksSQL := `
    CREATE TABLE IF NOT EXISTS tasks (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        title TEXT NOT NULL,
        description TEXT,
        completed BOOLEAN NOT NULL CHECK (completed IN (0,1)),
        created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
        updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
    );`

	_, err = DB.Exec(createTableTasksSQL)
	if err != nil {
		log.Fatalf("failed to create tasks table: %v", err)
	}

	createTableUsersSQL := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT UNIQUE NOT NULL,
		password TEXT NOT NULL
	);`

	_, err = DB.Exec(createTableUsersSQL)
	if err != nil {
		log.Fatalf("failed to create users table: %v", err)
	}
}

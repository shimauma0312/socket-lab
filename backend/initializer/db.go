package initializer

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

func InitDB() *sql.DB {
	var err error
	// DBファイルが存在しない場合は作成される
	db, err := sql.Open("sqlite3", "./socket-lab.db")
	if err != nil {
		log.Fatal(err)
	}

	// テーブル作成
	createTableSQL := `CREATE TABLE IF NOT EXISTS users (
		"id" integer NOT NULL PRIMARY KEY AUTOINCREMENT,		
		"username" TEXT,
		"password" TEXT
	);`

	_, err = db.Exec(createTableSQL)
	if err != nil {
		log.Fatal(err)
	}

	// Seedデータ確認
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if err != nil {
		log.Fatal(err)
	}

	if count == 0 {
		log.Println("Seeding database...")
		insertUserSQL := `INSERT INTO users (username, password) VALUES (?, ?)`
		statement, err := db.Prepare(insertUserSQL)
		if err != nil {
			log.Fatal(err)
		}
		_, err = statement.Exec("admin", "password")
		if err != nil {
			log.Fatal(err)
		}
		_, err = statement.Exec("user1", "password")
		if err != nil {
			log.Fatal(err)
		}
		_, err = statement.Exec("user2", "password")
		if err != nil {
			log.Fatal(err)
		}
		_, err = statement.Exec("user3", "password")
		if err != nil {
			log.Fatal(err)
		}
		_, err = statement.Exec("user4", "password")
		if err != nil {
			log.Fatal(err)
		}
		_, err = statement.Exec("user5", "password")
		if err != nil {
			log.Fatal(err)
		}
		log.Println("Database seeded.")
	}

	return db
}

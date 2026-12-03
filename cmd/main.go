package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	dsn := "root:@tcp(127.0.0.1:3306)/db_school?parseTime=true"
	conn, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	if err := conn.Ping(); err != nil {
		log.Fatal("MySQL connection failed:", err)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal(err)
	}

	_, err = conn.Exec(`
		INSERT INTO users (username, password_hash, role)
		VALUES (?, ?, 'admin')
		ON DUPLICATE KEY UPDATE password_hash = VALUES(password_hash), role = 'admin'
	`, "admin", string(hash))
	if err != nil {
		log.Fatal("Failed to seed admin:", err)
	}

	fmt.Println("Admin user seeded successfully (admin / admin123)")
}

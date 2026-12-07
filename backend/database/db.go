package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	_ "github.com/go-sql-driver/mysql"
	_ "modernc.org/sqlite"
)

// Dialect: "mysql" | "sqlite"
var Dialect = "sqlite"

func Connect(dsn, dbName string) *sql.DB {
	db, err := sql.Open("mysql", dsn)
	if err == nil && db.Ping() == nil {
		Dialect = "mysql"
		db.SetMaxOpenConns(25)
		db.SetMaxIdleConns(5)
		fmt.Println("✓ Conectado a MySQL:", dbName)
		return db
	}
	if db != nil {
		_ = db.Close()
	}
	log.Println("⚠ MySQL no disponible → usando SQLite local (pos_sap.db)")

	path := os.Getenv("SQLITE_PATH")
	if path == "" {
		// En Cloud Foundry el FS es efímero y el cwd es el app root.
		if os.Getenv("VCAP_APPLICATION") != "" {
			path = "pos_sap.db"
		} else {
			path = filepath.Join("..", "pos_sap.db")
		}
	}
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	_ = os.MkdirAll(filepath.Dir(path), 0755)

	db, err = sql.Open("sqlite", path)
	if err != nil {
		log.Fatalf("Error abriendo SQLite: %v", err)
	}
	if _, err := db.Exec(`PRAGMA foreign_keys = ON`); err != nil {
		log.Fatalf("PRAGMA sqlite: %v", err)
	}
	if err := db.Ping(); err != nil {
		log.Fatalf("Error SQLite: %v", err)
	}
	Dialect = "sqlite"
	InitSQLite(db)
	fmt.Println("✓ Conectado a SQLite:", path)
	return db
}

func NextDocNumber(tx *sql.Tx, docType string) (string, error) {
	q := `SELECT prefix, next_number FROM doc_sequences WHERE doc_type = ?`
	if Dialect == "mysql" {
		q += ` FOR UPDATE`
	}
	var prefix string
	var next int
	err := tx.QueryRow(q, docType).Scan(&prefix, &next)
	if err != nil {
		return "", err
	}
	_, err = tx.Exec(`UPDATE doc_sequences SET next_number = next_number + 1 WHERE doc_type = ?`, docType)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s-%06d", prefix, next), nil
}

func SQL(q string) string {
	if Dialect != "sqlite" {
		return q
	}
	q = strings.ReplaceAll(q, "CURDATE()", "date('now')")
	q = strings.ReplaceAll(q, " FOR UPDATE", "")
	q = strings.ReplaceAll(q, "CONCAT(IFNULL(notes,''), ?)", "IFNULL(notes,'') || ?")
	q = strings.ReplaceAll(q, "GREATEST(balance - ?, 0)", "MAX(balance - ?, 0)")
	return q
}

package main

import (
	"database/sql"
	"fmt"
	"os"
)

// LoadUser builds a query by concatenating user input.
func LoadUser(db *sql.DB, name string) (*sql.Rows, error) {
	return db.Query("SELECT * FROM users WHERE name = '" + name + "'")
}

// ReadConfig ignores the error from os.Open and never closes the file.
func ReadConfig(path string) []byte {
	f, _ := os.Open(path)
	buf := make([]byte, 1024)
	f.Read(buf)
	fmt.Println("read", path)
	return buf
}

package main

import (
	"database/sql"
	"errors"
	"fmt"

	_ "modernc.org/sqlite"
)

type Database struct {
	conn *sql.DB
}

// SetupDB initializes the database and returns a connection pool
func setupDB() (*Database, error) {
	// 1. Open the database file (creates it if it doesn't exist)
	db, err := sql.Open("sqlite", "./server/utils/mcp-db.db")
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// 2. Test the connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &Database{conn: db}, nil
}

// Method -> part of Database Struct
func (db *Database) GetAllTableNames() ([]string, error) {
	dbConn := db.conn

	query := `SELECT name 
              FROM sqlite_master 
              WHERE type = 'table' 
              AND name NOT LIKE 'sqlite_%';`

	rows, err := dbConn.Query(query)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	var tableNameSlice []string
	var errs error

	for rows.Next() {
		var tableName string

		//  "Scan" the database column value into your Go variable
		err := rows.Scan(&tableName)
		// Check if the datatype is the same or is it not null
		if err != nil {
			errs = errors.Join(errs, fmt.Errorf("Iteration error: %w", err))
			continue
		}

		tableNameSlice = append(tableNameSlice, tableName)
	}

	//Check if any errors occurred during the iteration (like losing connection etc)
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("Iteration error: %w", err)
	}

	return tableNameSlice, nil
}

func main() {
	db, _ := setupDB()
	res, err := db.GetAllTableNames()

	if err != nil {
		fmt.Print(err)
	} else {
		fmt.Print(res)
	}
}

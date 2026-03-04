package utils

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"

	_ "modernc.org/sqlite"

	"github.com/joho/godotenv"
)

type Database struct {
	conn *sql.DB
}

// SetupDB initializes the database and returns a connection pool
func SetupDB() (*Database, error) {
	err := godotenv.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load .env file: %w", err)
	}

	dbPath := os.Getenv("SQLITE_PATH")

	// 1. Open the database file (creates it if it doesn't exist)
	db, err := sql.Open("sqlite", dbPath)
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

func (db *Database) DescribeTable(tableName string) (string, int, error) {
	dbConn := db.conn

	query := fmt.Sprintf(`SELECT sql FROM sqlite_schema WHERE name = '%s';`, tableName)
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s;`, tableName)

	var count int

	err := db.conn.QueryRow(countQuery).Scan(&count)
	if err != nil {
		return "", 0, fmt.Errorf("failed to get count: %w", err)
	}

	rows, err := dbConn.Query(query)
	if err != nil {
		return "", 0, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	var tableInfo string

	rows.Next()
	rows.Scan(&tableInfo)

	tableInfo = strings.ReplaceAll(tableInfo, "\r", "")
	tableInfo = strings.ReplaceAll(tableInfo, "\n", " ")

	//Check if any errors occurred during the iteration (like losing connection etc)
	if err = rows.Err(); err != nil {
		return "", 0, fmt.Errorf("Iteration error: %w", err)
	}

	return tableInfo, count, nil
}

func (db *Database) ExecuteQuery(query string, limit int, offset int) ([]string, bool, error) {
	dbConn := db.conn

	const DEFAULT_LIMIT int = 100

	query = strings.TrimSuffix(strings.TrimSpace(query), ";")

	// Prevent AI from modifying the DB
	forbiddenOperations := []string{"DELETE", "DROP", "TRUNCATE", "UPDATE", "INSERT", "ALTER"}
	upperQuery := strings.ToUpper(query)

	for _, word := range forbiddenOperations {
		if strings.Contains(upperQuery, word) {
			return nil, false, fmt.Errorf("security error: command '%s' is not allowed in read-only mode", word)
		}
	}

	// Adding LIMIT to query
	// + 1 technique to know if there is a second page
	if strings.Contains(strings.ToUpper(query), "LIMIT") {
	} else if limit == 0 {
		query = fmt.Sprintf(`%v LIMIT %v`, query, DEFAULT_LIMIT+1)
	} else if offset == 0 {
		query = fmt.Sprintf(`%v LIMIT %v`, query, limit+1)
	} else {
		query = fmt.Sprintf(`%v LIMIT %v OFFSET %v`, query, limit+1, offset)
	}

	rows, err := dbConn.Query(query)
	if err != nil {
		return nil, false, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		return nil, false, fmt.Errorf("fetching columns failed: %w", err)
	}

	var tableRows []string
	var errs error

	for rows.Next() {
		// Create a slice of interface{} to hold each column value
		values := make([]interface{}, len(cols))
		valuePtrs := make([]interface{}, len(cols))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		err := rows.Scan(valuePtrs...)
		if err != nil {
			errs = errors.Join(errs, fmt.Errorf("Iteration error: %w", err))
			continue
		}

		// Format the row as "col1=val1, col2=val2, ..."
		parts := make([]string, len(cols))
		for i, col := range cols {
			parts[i] = fmt.Sprintf("%s=%v", col, values[i])
		}
		tableRows = append(tableRows, strings.Join(parts, ", "))
	}

	//Check if any errors occurred during the iteration (like losing connection etc)
	if err = rows.Err(); err != nil {
		return nil, false, fmt.Errorf("Iteration error: %w", err)
	}

	hasMore := false
	var tempLimit int

	if limit == 0 {
		tempLimit = DEFAULT_LIMIT
	} else {
		tempLimit = limit
	}

	if len(tableRows) > tempLimit {
		hasMore = true
		tableRows = tableRows[:tempLimit] // remove the +1 case
	}

	return tableRows, hasMore, errs
}

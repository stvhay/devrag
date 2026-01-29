package vectordb

import (
	"database/sql"
	"fmt"
	"os"
	"strconv"

	sqlite_vec "github.com/asg017/sqlite-vec-go-bindings/cgo"
	_ "github.com/mattn/go-sqlite3"
)

type DB struct {
	conn       *sql.DB
	dimensions int
}

// Init initializes the SQLite database with specified embedding dimensions
func Init(dbPath string, dimensions int) (*DB, error) {
	fmt.Fprintf(os.Stderr, "[INFO] Initializing database: %s (dimensions: %d)\n", dbPath, dimensions)

	// Enable sqlite-vec extension for all connections
	sqlite_vec.Auto()

	conn, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Verify sqlite-vec is loaded
	var vecVersion string
	err = conn.QueryRow("SELECT vec_version()").Scan(&vecVersion)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to load sqlite-vec extension: %w", err)
	}
	fmt.Fprintf(os.Stderr, "[INFO] sqlite-vec version: %s\n", vecVersion)

	// Enable foreign keys
	if _, err := conn.Exec("PRAGMA foreign_keys = ON"); err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to enable foreign keys: %w", err)
	}

	// Create base tables
	if _, err := conn.Exec(baseSchemaSQL); err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to create base schema: %w", err)
	}

	// Check if vec_chunks exists and verify dimensions
	existingDims, err := getStoredDimensions(conn)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to check existing dimensions: %w", err)
	}

	if existingDims > 0 && existingDims != dimensions {
		conn.Close()
		return nil, fmt.Errorf("dimension mismatch: database has %d dimensions but config specifies %d. Delete %s to recreate with new dimensions", existingDims, dimensions, dbPath)
	}

	// Create vec_chunks virtual table with specified dimensions
	if _, err := conn.Exec(vecChunksSchemaSQL(dimensions)); err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to create vec_chunks table: %w", err)
	}

	// Store dimensions in metadata
	if _, err := conn.Exec("INSERT OR REPLACE INTO db_metadata (key, value) VALUES ('dimensions', ?)", strconv.Itoa(dimensions)); err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to store dimensions metadata: %w", err)
	}

	fmt.Fprintf(os.Stderr, "[INFO] Database initialized successfully\n")

	return &DB{conn: conn, dimensions: dimensions}, nil
}

// getStoredDimensions returns the dimensions stored in db_metadata, or 0 if not found
func getStoredDimensions(conn *sql.DB) (int, error) {
	var value string
	err := conn.QueryRow("SELECT value FROM db_metadata WHERE key = 'dimensions'").Scan(&value)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, nil // No dimensions stored yet
		}
		// Table might not exist yet
		return 0, nil
	}
	return strconv.Atoi(value)
}

// GetDimensions returns the embedding dimensions for this database
func (db *DB) GetDimensions() int {
	return db.dimensions
}

// Close closes the database connection
func (db *DB) Close() error {
	return db.conn.Close()
}

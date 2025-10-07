package migrations

import (
	"database/sql"
	"fmt"
	"log"
	"os"
)

func RunMigration(db *sql.DB) error {
	var exists bool
	err := db.QueryRow(`
        SELECT EXISTS(
            SELECT FROM information_schema.tables 
            WHERE table_name = 'books'
        );
    `).Scan(&exists)

	if err != nil {
		return fmt.Errorf("failed to check if books table exists: %v", err)
	}
	if exists {
		log.Println("Books table already exists, skipping migration")
		return nil
	}
	migrationSQL, err := os.ReadFile("migrations/001_create_books_table.sql")
	if err != nil {
		return fmt.Errorf("failed to read migration file: %v", err)
	}

	log.Println("Running migration: create_books_table")
	_, err = db.Exec(string(migrationSQL))
	if err != nil {
		return fmt.Errorf("failed to execute migration: %v", err)
	}

	log.Println("Migration completed successfully")
	return nil
}

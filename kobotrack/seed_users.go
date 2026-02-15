//go:build ignore

// seed_users.go - Run once after schema.sql to set proper password hashes.
//
//	Usage: go run seed_users.go
//
// This connects to the KoboTC database using the same env vars as main.go,
// generates bcrypt hashes for the two default accounts, and UPDATEs them
// in place.  It is idempotent: running it again is safe.
package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"

	_ "github.com/denisenkom/go-mssqldb"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
)

// defaultUsers maps email → plain-text password for the two seed accounts.
var defaultUsers = map[string]string{
	"admin@kobotrack.com":      "Admin123!",
	"accountant@kobotrack.com": "Accountant123!",
	"sysadmin@kobotrack.com":   "SysAdmin123!",
}

func main() {
	// Load .env if present (same as config.Load())
	godotenv.Load()

	server := getEnv("DB_SERVER", `localhost\AB3EXPRESS`)
	database := getEnv("DB_DATABASE", "KoboTC")
	trusted := getEnv("DB_TRUSTED_CONNECTION", "true") == "true"

	var connString string
	if trusted {
		connString = fmt.Sprintf("server=%s;database=%s;trusted_connection=yes", server, database)
	} else {
		port := getEnv("DB_PORT", "1433")
		connString = fmt.Sprintf("server=%s;database=%s;port=%s", server, database, port)
	}

	db, err := sql.Open("mssql", connString)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to connect to database: %v\n\nMake sure:\n  1. SQL Server is running\n  2. Instance name matches DB_SERVER in .env\n  3. schema.sql has been executed first", err)
	}

	// Seed system admin user if not present
	seedSystemAdmin(db)

	log.Println("Connected to KoboTC database")
	log.Println("Updating seed user password hashes...")

	updated := 0
	for email, plainPassword := range defaultUsers {
		hash, err := bcrypt.GenerateFromPassword([]byte(plainPassword), bcrypt.DefaultCost)
		if err != nil {
			log.Fatalf("Failed to hash password for %s: %v", email, err)
		}

		result, err := db.Exec(
			`UPDATE users SET password_hash = ? WHERE email = ?`,
			string(hash), email,
		)
		if err != nil {
			log.Fatalf("Failed to update %s: %v", email, err)
		}

		rows, _ := result.RowsAffected()
		if rows == 0 {
			log.Printf("  ⚠  %s not found — make sure schema.sql seed ran first", email)
		} else {
			log.Printf("  ✓  %s → hash updated", email)
			updated++
		}
	}

	if updated == 0 {
		log.Fatal("No users were updated. Run schema.sql first to seed the users table.")
	}

	// Verify by doing a round-trip compare
	log.Println("\nVerifying hashes...")
	for email, plainPassword := range defaultUsers {
		var storedHash string
		err := db.QueryRow(`SELECT password_hash FROM users WHERE email = ?`, email).Scan(&storedHash)
		if err != nil {
			log.Fatalf("  ✗  Failed to read %s: %v", email, err)
		}

		if err := bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(plainPassword)); err != nil {
			log.Fatalf("  ✗  Hash verification FAILED for %s", email)
		}
		log.Printf("  ✓  %s verified OK", email)
	}

	fmt.Println()
	fmt.Println("============================================================")
	fmt.Println("  Seed users ready. Login credentials:")
	fmt.Println("  ─────────────────────────────────────")
	fmt.Println("  Admin:      admin@kobotrack.com      / Admin123!")
	fmt.Println("  Accountant: accountant@kobotrack.com / Accountant123!")
	fmt.Println("============================================================")
	fmt.Println("  ⚠  Change these passwords after first login!")
	fmt.Println()
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); strings.TrimSpace(v) != "" {
		return v
	}
	return fallback
}

// Seed system admin user with global privileges
func seedSystemAdmin(db *sql.DB) {
	// Find default school id
	var schoolId int
	err := db.QueryRow(`SELECT TOP 1 id FROM schools ORDER BY id`).Scan(&schoolId)
	if err != nil {
		log.Printf("  ⚠  Could not find default school for system admin: %v", err)
		return
	}
	// Check if sysadmin exists
	var count int
	err = db.QueryRow(`SELECT COUNT(*) FROM users WHERE email = ?`, "sysadmin@kobotrack.com").Scan(&count)
	if err != nil {
		log.Printf("  ⚠  Could not check for system admin user: %v", err)
		return
	}
	if count == 0 {
		// Insert system admin user
		hash, _ := bcrypt.GenerateFromPassword([]byte("SysAdmin123!"), bcrypt.DefaultCost)
		_, err := db.Exec(`INSERT INTO users (school_id, user_id, email, password_hash, full_name, role, is_active) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			schoolId, "USRsysadmin001", "sysadmin@kobotrack.com", string(hash), "System Admin", "system_admin", 1)
		if err != nil {
			log.Printf("  ⚠  Failed to seed system admin user: %v", err)
		} else {
			log.Printf("  ✓  sysadmin@kobotrack.com seeded (global privileges)")
		}
	} else {
		log.Printf("  ✓  sysadmin@kobotrack.com already exists")
	}
}

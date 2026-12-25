package config

import (
	"database/sql"
	"log"
	"os"
	"strings"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func StartDB() {
	settings := []struct{ key, env string }{
		{"host", "DB_HOST"},
		{"port", "DB_PORT"},
		{"user", "DB_USER"},
		{"password", "DB_PASSWORD"},
		{"dbname", "DB_NAME"},
		{"sslmode", "DB_SSLMODE"},
	}

	// Só entram as variáveis preenchidas: um valor vazio ("password= dbname=...")
	// faria o parser ler o próximo par como valor
	var parts []string
	for _, s := range settings {
		if value := os.Getenv(s.env); value != "" {
			parts = append(parts, s.key+"='"+dsnEscaper.Replace(value)+"'")
		}
	}

	var err error
	DB, err = sql.Open("postgres", strings.Join(parts, " "))
	if err != nil {
		log.Fatalf("Failed to configure database: %v", err)
	}

	if err := DB.Ping(); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	log.Println("PostgreSQL connection established")
}

var dsnEscaper = strings.NewReplacer(`\`, `\\`, `'`, `\'`)

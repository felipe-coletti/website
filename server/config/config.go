package config

import (
	"context"
	"log"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

var DB *pgxpool.Pool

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

	ctx := context.Background()

	var err error
	DB, err = pgxpool.New(ctx, strings.Join(parts, " "))
	if err != nil {
		log.Fatalf("Failed to configure database: %v", err)
	}

	if err := DB.Ping(ctx); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	log.Println("PostgreSQL connection established")
}

var dsnEscaper = strings.NewReplacer(`\`, `\\`, `'`, `\'`)

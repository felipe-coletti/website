package config

import (
	"database/sql"
	"os"
	"strings"

	_ "github.com/lib/pq"
)

type Database struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

// DatabaseFromEnv lê as variáveis DB_*; só os programas (cmd e main) chamam
func DatabaseFromEnv() Database {
	return Database{
		Host:     os.Getenv("DB_HOST"),
		Port:     os.Getenv("DB_PORT"),
		User:     os.Getenv("DB_USER"),
		Password: os.Getenv("DB_PASSWORD"),
		Name:     os.Getenv("DB_NAME"),
		SSLMode:  os.Getenv("DB_SSLMODE"),
	}
}

// OpenDB abre o pool de conexões e confirma que o banco responde
func OpenDB(d Database) (*sql.DB, error) {
	settings := []struct{ key, value string }{
		{"host", d.Host},
		{"port", d.Port},
		{"user", d.User},
		{"password", d.Password},
		{"dbname", d.Name},
		{"sslmode", d.SSLMode},
	}

	// Só entram os valores preenchidos: um valor vazio ("password= dbname=...")
	// faria o parser ler o próximo par como valor
	var parts []string
	for _, s := range settings {
		if s.value != "" {
			parts = append(parts, s.key+"='"+dsnEscaper.Replace(s.value)+"'")
		}
	}

	db, err := sql.Open("postgres", strings.Join(parts, " "))
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

var dsnEscaper = strings.NewReplacer(`\`, `\\`, `'`, `\'`)

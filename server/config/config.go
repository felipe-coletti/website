package config

import (
	"database/sql"
	"os"
	"strings"

	_ "github.com/lib/pq"
)

// Database holds the connection settings; empty fields are left to the driver's defaults.
type Database struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

// DatabaseFromEnv reads the DB_* variables; only the programs (cmd and main) call it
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

// OpenDB opens the connection pool and checks that the database responds
func OpenDB(d Database) (*sql.DB, error) {
	settings := []struct{ key, value string }{
		{"host", d.Host},
		{"port", d.Port},
		{"user", d.User},
		{"password", d.Password},
		{"dbname", d.Name},
		{"sslmode", d.SSLMode},
	}

	// Only filled values go in: an empty value ("password= dbname=...")
	// would make the parser read the next pair as the value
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

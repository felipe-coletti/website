// Admin: a server separate from the public site, for local use only. It listens only on 127.0.0.1
// and is the only place with write routes; the production binary (../../main.go) has none.
//
//	go run ./cmd/admin                  starts the admin (http://127.0.0.1:8081)
//	go run ./cmd/admin hash-password    generates ADMIN_PASSWORD_HASH for the .env
package main

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
	"website-backend/admin"
	"website-backend/config"
	"website-backend/storage"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "hash-password" {
		hashPassword()
		return
	}

	if err := config.LoadEnv(".env"); err != nil && !config.IsNotExist(err) {
		log.Fatalf("Failed to read .env: %v", err)
	}

	db, err := config.OpenDB(config.DatabaseFromEnv())
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	log.Println("PostgreSQL connection established")

	passwordHash := os.Getenv("ADMIN_PASSWORD_HASH")
	if passwordHash == "" {
		log.Fatal("ADMIN_PASSWORD_HASH is not set. Generate it with: go run ./cmd/admin hash-password")
	}

	store, err := storage.New(storage.Config{
		AccountID:       os.Getenv("R2_ACCOUNT_ID"),
		AccessKeyID:     os.Getenv("R2_ACCESS_KEY_ID"),
		SecretAccessKey: os.Getenv("R2_SECRET_ACCESS_KEY"),
		Bucket:          os.Getenv("R2_BUCKET"),
		Endpoint:        os.Getenv("R2_ENDPOINT"),
	}, time.Now)
	if errors.Is(err, storage.ErrNotConfigured) {
		log.Println("Warning: R2 is not configured, image uploads are disabled")
	} else if err != nil {
		log.Fatalf("Failed to configure storage: %v", err)
	}

	port := os.Getenv("ADMIN_PORT")
	if port == "" {
		port = "8081"
	}

	adminDir := os.Getenv("ADMIN_DIR")
	if adminDir == "" {
		adminDir = "../admin"
	}

	app, err := admin.New(admin.Config{
		DB:           db,
		PasswordHash: passwordHash,
		Storage:      store,
		ImagesURL:    os.Getenv("IMAGES_URL"),
		Port:         port,
		Now:          time.Now,
	})
	if err != nil {
		log.Fatal(err)
	}

	// Always on the loopback: other machines can't reach the admin, not even on the local network
	address := "127.0.0.1:" + port
	log.Printf("Admin running at http://%s", address)

	server := &http.Server{
		Addr:              address,
		Handler:           app.Handler(adminDir),
		ReadHeaderTimeout: 10 * time.Second,
	}

	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Failed to start admin: %v", err)
	}
}

func hashPassword() {
	fmt.Print("Password: ")

	password, err := bufio.NewReader(os.Stdin).ReadString('\n')
	password = strings.TrimRight(password, "\r\n")

	if err != nil && password == "" {
		log.Fatal("No password given")
	}

	hash, err := admin.HashPassword(password)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("\nAdd to server/.env:\nADMIN_PASSWORD_HASH=%s\n", hash)
}

package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/Oluwaseyieniola/Not-so-smart-contracts/gateway/internal/auth"
	"github.com/Oluwaseyieniola/Not-so-smart-contracts/gateway/internal/config"
	"github.com/Oluwaseyieniola/Not-so-smart-contracts/gateway/internal/database"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	legalName := strings.TrimSpace(os.Getenv("MERCHANT_LEGAL_NAME"))
	displayName := strings.TrimSpace(os.Getenv("MERCHANT_DISPLAY_NAME"))
	if legalName == "" || displayName == "" {
		log.Fatal("MERCHANT_LEGAL_NAME and MERCHANT_DISPLAY_NAME are required")
	}
	plainKey, prefix, digest, err := auth.GenerateAPIKey(cfg.APIKeyPepper)
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	db, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	tx, err := db.Begin(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var merchantID string
	err = tx.QueryRow(ctx, `
		INSERT INTO merchants (legal_name, display_name, status, default_currency)
		VALUES ($1, $2, 'pending', 'AED')
		RETURNING id::text
	`, legalName, displayName).Scan(&merchantID)
	if err != nil {
		log.Fatal(err)
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO merchant_api_credentials (merchant_id, key_prefix, secret_hash, status)
		VALUES ($1, $2, $3, 'active')
	`, merchantID, prefix, digest)
	if err != nil {
		log.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Merchant provisioned.")
	fmt.Printf("Merchant ID: %s\n", merchantID)
	fmt.Printf("API key (shown once; store in a secrets manager): %s\n", plainKey)
}

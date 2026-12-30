package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/Oluwaseyieniola/Not-so-smart-contracts/gateway/internal/auth"
	"github.com/Oluwaseyieniola/Not-so-smart-contracts/gateway/internal/config"
	"github.com/Oluwaseyieniola/Not-so-smart-contracts/gateway/internal/database"
)

const (
	merchantID = "ea51153b-71c5-4883-9532-65c764c3a500"
	keyPath    = ".local/merchant-api-key.txt"
)

func run() error {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	plain, prefix, digest, err := auth.GenerateAPIKey(cfg.APIKeyPepper)
	if err != nil {
		return fmt.Errorf("generate API key: %w", err)
	}

	pool, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer pool.Close()

	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var status string
	err = tx.QueryRow(ctx,
		`SELECT status FROM merchants WHERE id = $1 FOR UPDATE`,
		merchantID,
	).Scan(&status)
	if err != nil {
		return fmt.Errorf("find merchant: %w", err)
	}
	if status != "active" {
		return fmt.Errorf("merchant is not active (status: %s)", status)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO merchant_api_credentials
			(merchant_id, key_prefix, secret_hash, status)
		VALUES ($1, $2, $3, 'active')
	`, merchantID, prefix, digest)
	if err != nil {
		return fmt.Errorf("insert credential: %w", err)
	}

	file, err := os.OpenFile(
		keyPath,
		os.O_WRONLY|os.O_CREATE|os.O_EXCL,
		0600,
	)
	if err != nil {
		return fmt.Errorf("create key file (refusing to overwrite): %w", err)
	}

	fileCreated := true
	committed := false
	defer func() {
		if !committed {
			if fileCreated {
				_ = os.Remove(keyPath)
			}
		}
	}()

	if _, err := file.WriteString(plain + "\n"); err != nil {
		_ = file.Close()
		return fmt.Errorf("write key file: %w", err)
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return fmt.Errorf("sync key file: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close key file: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit credential: %w", err)
	}

	committed = true
	fileCreated = false

	fmt.Println("New merchant API credential created successfully.")
	fmt.Println("Merchant ID:", merchantID)
	fmt.Println("Key prefix:", prefix)
	fmt.Println("Credential file:", keyPath)
	fmt.Println("File permissions: 0600")
	fmt.Println("The plaintext key was not printed.")

	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		os.Exit(1)
	}
}

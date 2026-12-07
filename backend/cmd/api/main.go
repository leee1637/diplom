package main

import (
	"bagkontur.local/app/internal/ai"
	"bagkontur.local/app/internal/config"
	"bagkontur.local/app/internal/handler"
	"bagkontur.local/app/internal/repository"
	"bagkontur.local/app/internal/service"
	"context"
	"database/sql"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"golang.org/x/crypto/bcrypt"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	cfg := config.Load()
	if len(cfg.JWTSecret) < 32 {
		log.Fatal("JWT_SECRET must be at least 32 characters")
	}
	if cfg.BootstrapAdminPassword == "" {
		log.Fatal("BOOTSTRAP_ADMIN_PASSWORD is required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err = db.PingContext(ctx); err != nil {
		log.Fatal(err)
	}
	goose.SetDialect("postgres")
	if err = goose.Up(db, "migrations"); err != nil {
		log.Fatal(err)
	}
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	store := &repository.Store{Pool: pool}
	hash, err := bcrypt.GenerateFromPassword([]byte(cfg.BootstrapAdminPassword), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal(err)
	}
	if err = store.Bootstrap(ctx, cfg.BootstrapOrgSlug, cfg.BootstrapOrgName, cfg.BootstrapAdminEmail, cfg.BootstrapAdminName, string(hash)); err != nil {
		log.Fatal(err)
	}
	var provider ai.Provider = ai.Disabled{}
	if cfg.AIProvider == "openai_compatible" {
		if cfg.AIBaseURL == "" || cfg.AIAPIKey == "" || cfg.AIModel == "" {
			log.Fatal("AI_BASE_URL, AI_API_KEY and AI_MODEL are required for openai_compatible")
		}
		provider = ai.OpenAICompatible{BaseURL: cfg.AIBaseURL, APIKey: cfg.AIAPIKey, Model: cfg.AIModel, SystemPrompt: cfg.AISystemPrompt, Client: &http.Client{Timeout: cfg.AIRequestTimeout()}}
	} else if cfg.AIProvider != "disabled" {
		log.Fatalf("unsupported AI_PROVIDER %q; local provider is planned behind the same interface", cfg.AIProvider)
	}
	app := &service.Service{Store: store, Config: cfg, AI: provider}
	api := &handler.API{S: app, JWTSecret: cfg.JWTSecret}
	server := api.Router()
	addr := "0.0.0.0:" + cfg.Port
	log.Printf("BagKontur API listening on %s", addr)
	if err = server.Run(addr); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

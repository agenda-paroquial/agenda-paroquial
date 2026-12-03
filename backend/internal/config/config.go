package config

import (
	"crypto/rand"
	"encoding/hex"
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port             string
	DatabaseURL      string
	JWTSecret        string
	GoogleClientID   string
	UploadDir        string
	AppURL           string
	MetaAppID        string
	MetaAppSecret    string
	Environment      string
	MaxAdminsDefault int
	WaitlistHoursDef int
}

func LoadConfig() *Config {
	_ = godotenv.Load()

	port := getEnv("PORT", "8080")
	dbURL := getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/agenda_paroquial?sslmode=disable")
	jwtSecret := os.Getenv("JWT_SECRET")
	googleClientID := getEnv("GOOGLE_CLIENT_ID", "")
	uploadDir := getEnv("UPLOAD_DIR", "./uploads")
	appURL := getEnv("APP_URL", "http://localhost:5173")
	metaAppID := getEnv("META_APP_ID", "")
	metaAppSecret := getEnv("META_APP_SECRET", "")
	env := getEnv("ENVIRONMENT", "development")
	if jwtSecret == "" && env == "development" {
		var key [32]byte
		if _, err := rand.Read(key[:]); err != nil {
			log.Fatal("não foi possível gerar chave local")
		}
		jwtSecret = hex.EncodeToString(key[:])
	}
	if os.Getenv("SUPABASE_URL") == "" && (len(jwtSecret) < 32 || jwtSecret == "paroquia-secret-token-key-2026-safe-production" || jwtSecret == "paroquia-secret-jwt-key-producao-2026" || jwtSecret == "sua-chave-secreta-de-producao-com-pelo-menos-32-caracteres") {
		log.Fatal("JWT_SECRET deve ser uma chave aleatória exclusiva de pelo menos 32 caracteres")
	}

	return &Config{
		Port:             port,
		DatabaseURL:      dbURL,
		JWTSecret:        jwtSecret,
		GoogleClientID:   googleClientID,
		UploadDir:        uploadDir,
		AppURL:           appURL,
		MetaAppID:        metaAppID,
		MetaAppSecret:    metaAppSecret,
		Environment:      env,
		MaxAdminsDefault: 2,
		WaitlistHoursDef: 24,
	}
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

package config

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/diagnoxix/adapters/db"
	"github.com/diagnoxix/core/utils"
	"github.com/joho/godotenv"
)

// loadDotEnv loads variables from a .env file if present. It only warns on failure.
func loadDotEnv() {
	if err := godotenv.Load(".env"); err != nil {
		fmt.Println("Warning: .env file not found, using system environment variables")
	}
}

func DBConfig() db.DBConfig {
	return db.DBConfig{
		MaxConns:          20, // Increased for production load
		MinConns:          5,  // Increased minimum connections
		ConnTimeout:       15 * time.Second,
		MaxConnLifetime:   30 * time.Minute,
		MaxConnIdleTime:   5 * time.Minute,
		HealthCheckPeriod: time.Minute,
	}
}

type EnvConfiguration struct {
	Port         string
	DatabaseURL  string
	JWTKey       string
	AllowOrigins string
	AppURL       string
	// Google OAuth Configuration
	GoogleClientID     string
	GoogleClientSecret string
	GoogleRedirectURL  string
	// Generated token
	TokenExpired string
	// Email Service for SendGRID
	SendGridAPIKey string
	// Email Service
	EmailUsername    string
	EmailAppPassword string
	EmailFromAddress string
	EmailType        string
	EmailHost        string
	EmailPort        string
	// Paystack Service
	PaystackBaseURL   string
	PaystackSecretKey string
	PaystackPublicKey string
	// Meta WhatsApp configuration
	WhatsAppAccessToken string
	MetaAccessToken     string
	MetaPhoneNumberID   string
	MetaAppSecret       string
	MetaVerifyToken     string
	MetaGraphAPIVersion string
	// OPEN API
	OpenAPIKey string
	// MONGODB_URL
	MongoDBURL string
	// Redis Cache
	RedisURL string

	// Legacy aliases retain compatibility with existing main and core call sites.
	//revive:disable:var-naming
	PORT                   string
	DATABASE_URL           string
	JWT_KEY                string
	ALLOW_ORIGINS          string
	APP_URL                string
	GOOGLE_CLIENT_ID       string
	GOOGLE_CLIENT_SECRET   string
	GOOGLE_REDIRECT_URL    string
	TOKEN_EXPIRED          string
	SEND_GRID_API_KEY      string
	EMAIL_USERNAME         string
	EMAIL_APP_PASSWORD     string
	EMAIL_FROM_ADDRESS     string
	EMAIL_TYPE             string
	EMAIL_HOST             string
	EMAIL_PORT             string
	PAYSTACK_BASE_URL      string
	PAYSTACK_SECRET_KEY    string
	PAYSTACK_PUBLIC_KEY    string
	WHATSAPP_ACCESS_TOKEN  string
	META_ACCESS_TOKEN      string
	META_PHONE_NUMBER_ID   string
	META_APP_SECRET        string
	META_VERIFY_TOKEN      string
	META_GRAPH_API_VERSION string
	OPEN_API_KEY           string
	MONGODB_URL            string
	REDIS_URL              string
	//revive:enable:var-naming
}

// LoadEnvironmentVariables loads configuration from env and .env for the MEDIVUE service.
func LoadEnvironmentVariables() (*EnvConfiguration, error) {
	loadDotEnv()

	cfg := &EnvConfiguration{
		Port:                os.Getenv("PORT"),
		DatabaseURL:         os.Getenv("DATABASE_URL"),
		AppURL:              os.Getenv("APP_URL"),
		EmailHost:           os.Getenv("EMAIL_HOST"),
		EmailType:           os.Getenv("EMAIL_TYPE"),
		EmailPort:           os.Getenv("EMAIL_PORT"),
		JWTKey:              os.Getenv("JWT_SECRET_KEY"),
		OpenAPIKey:          os.Getenv("OPEN_API_KEY"),
		AllowOrigins:        os.Getenv("ALLOW_ORIGINS"),
		GoogleClientID:      os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret:  os.Getenv("GOOGLE_CLIENT_SECRET"),
		GoogleRedirectURL:   os.Getenv("GOOGLE_REDIRECT_URL"),
		SendGridAPIKey:      os.Getenv("SEND_GRID_API_KEY"),
		EmailAppPassword:    os.Getenv("EMAIL_APP_PASSWORD"),
		EmailUsername:       os.Getenv("EMAIL_USERNAME"),
		EmailFromAddress:    os.Getenv("EMAIL_FROM_ADDRESS"),
		PaystackBaseURL:     os.Getenv("PAYSTACK_BASE_URL"),
		PaystackPublicKey:   os.Getenv("PAYSTACK_PUBLIC_KEY"),
		PaystackSecretKey:   os.Getenv("PAYSTACK_SECRET_KEY"),
		WhatsAppAccessToken: os.Getenv("WHATSAPP_ACCESS_TOKEN"),
		MetaAccessToken:     os.Getenv("META_ACCESS_TOKEN"),
		MetaPhoneNumberID:   os.Getenv("META_PHONE_NUMBER_ID"),
		MetaAppSecret:       os.Getenv("META_APP_SECRET"),
		MetaVerifyToken:     os.Getenv("META_VERIFY_TOKEN"),
		MetaGraphAPIVersion: os.Getenv("META_GRAPH_API_VERSION"),
		RedisURL:            os.Getenv("REDIS_URL"),
		MongoDBURL:          os.Getenv("MONGODB_URL"),
		TokenExpired:        os.Getenv("TOKEN_EXPIRED"),
	}
	cfg.setLegacyFields()

	// Validate required fields
	if cfg.Port == "" {
		return nil, errors.New("missing required environment variables: PORT")
	}

	// Validate Google OAuth config
	if cfg.GoogleClientID == "" || cfg.GoogleClientSecret == "" {
		utils.Warn("Google OAuth configuration is incomplete. Google login will be unavailable.")
	}

	return cfg, nil
}

func (cfg *EnvConfiguration) setLegacyFields() {
	cfg.PORT = cfg.Port
	cfg.DATABASE_URL = cfg.DatabaseURL
	cfg.JWT_KEY = cfg.JWTKey
	cfg.ALLOW_ORIGINS = cfg.AllowOrigins
	cfg.APP_URL = cfg.AppURL
	cfg.GOOGLE_CLIENT_ID = cfg.GoogleClientID
	cfg.GOOGLE_CLIENT_SECRET = cfg.GoogleClientSecret
	cfg.GOOGLE_REDIRECT_URL = cfg.GoogleRedirectURL
	cfg.TOKEN_EXPIRED = cfg.TokenExpired
	cfg.SEND_GRID_API_KEY = cfg.SendGridAPIKey
	cfg.EMAIL_USERNAME = cfg.EmailUsername
	cfg.EMAIL_APP_PASSWORD = cfg.EmailAppPassword
	cfg.EMAIL_FROM_ADDRESS = cfg.EmailFromAddress
	cfg.EMAIL_TYPE = cfg.EmailType
	cfg.EMAIL_HOST = cfg.EmailHost
	cfg.EMAIL_PORT = cfg.EmailPort
	cfg.PAYSTACK_BASE_URL = cfg.PaystackBaseURL
	cfg.PAYSTACK_SECRET_KEY = cfg.PaystackSecretKey
	cfg.PAYSTACK_PUBLIC_KEY = cfg.PaystackPublicKey
	cfg.WHATSAPP_ACCESS_TOKEN = cfg.WhatsAppAccessToken
	cfg.META_ACCESS_TOKEN = cfg.MetaAccessToken
	cfg.META_PHONE_NUMBER_ID = cfg.MetaPhoneNumberID
	cfg.META_APP_SECRET = cfg.MetaAppSecret
	cfg.META_VERIFY_TOKEN = cfg.MetaVerifyToken
	cfg.META_GRAPH_API_VERSION = cfg.MetaGraphAPIVersion
	cfg.OPEN_API_KEY = cfg.OpenAPIKey
	cfg.MONGODB_URL = cfg.MongoDBURL
	cfg.REDIS_URL = cfg.RedisURL
}

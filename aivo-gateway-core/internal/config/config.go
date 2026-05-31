package config

import (
	"os"
	"strconv"
)

// Config holds all environment variable values for the AIVO Gateway.
type Config struct {
	// Server
	ServerPort string
	GRPCPort   string

	// Postgres
	DatabaseURL    string
	DatabaseMaxConns int
	DatabaseMinConns int

	// Redis
	RedisURL string

	// Sentry
	SentryDSN string
	AppEnv    string

	// Xendit
	XenditAPIKey           string
	XenditCallbackSecret   string
	XenditInvoiceExpiryMin int

	// RPC (Web3)
	RPCBaseURL              string
	RPCSolanaURL            string
	ValidationCloudRPCURL   string

	// Security
	JWTSecret string

	// Internal gRPC / investor
	InvestorAuthToken string

	// Worker integration
	WorkerURL              string
	AivoOperationalWallet  string
	CORSAllowOrigins       string

	// Limits (B2C)
	SwapMinIDR          float64
	SwapMaxIDR          float64
	B2BMinIDR           float64
	B2BQRISMaxIDR       float64
	B2BVAMaxIDR         float64
	RateLimitMax        int
	RateLimitWindowHrs  int

	// Off-ramp on-chain verification
	OfframpSkipTxVerify bool
	OfframpIdrPerUSDC   float64
}

// Load reads all environment variables and returns a Config struct.
// No defaults are applied — missing required vars cause fatal exit.
func Load() *Config {
	return &Config{
		ServerPort:           getEnv("SERVER_PORT", "3000"),
		GRPCPort:             getEnv("GRPC_PORT", "50051"),
		DatabaseURL:          required("DATABASE_URL"),
		DatabaseMaxConns:     toIntEnv("DB_MAX_CONNS", 25),
		DatabaseMinConns:     toIntEnv("DB_MIN_CONNS", 5),
		RedisURL:             required("UPSTASH_REDIS_URL"),
		SentryDSN:           getEnv("SENTRY_DSN", ""),
		AppEnv:              getEnv("APP_ENV", "development"),
		XenditAPIKey:         required("XENDIT_API_KEY"),
		XenditCallbackSecret: getEnv("XENDIT_CALLBACK_SECRET", ""),
		XenditInvoiceExpiryMin: toIntEnv("XENDIT_INVOICE_EXPIRY_MIN", 15),
		RPCBaseURL:            getEnv("RPC_BASE_URL", "https://mainnet.base.org"),
		RPCSolanaURL:          getEnv("RPC_SOLANA_URL", ""),
		ValidationCloudRPCURL: getEnv("VALIDATION_CLOUD_RPC_URL", ""),
		JWTSecret:            required("JWT_SECRET"),
		InvestorAuthToken:    getEnv("INVESTOR_AUTH_TOKEN", ""),
		WorkerURL:            getEnv("WORKER_URL", "http://127.0.0.1:3001"),
		AivoOperationalWallet: getEnv("AIVO_OPERATIONAL_WALLET", ""),
		CORSAllowOrigins:     getEnv("CORS_ALLOW_ORIGINS", "https://aivo.sh,https://swap.aivo.sh,https://app.aivo.sh"),
		SwapMinIDR:           toFloatEnv("SWAP_MIN_IDR", 10000),
		SwapMaxIDR:           toFloatEnv("SWAP_MAX_IDR", 2000000),
		B2BMinIDR:            toFloatEnv("B2B_MIN_IDR", 10000),
		B2BQRISMaxIDR:        toFloatEnv("B2B_QRIS_MAX_IDR", 5000000),
		B2BVAMaxIDR:          toFloatEnv("B2B_VA_MAX_IDR", 5000000000),
		RateLimitMax:         toIntEnv("RATE_LIMIT_MAX", 3),
		RateLimitWindowHrs:   toIntEnv("RATE_LIMIT_WINDOW_HRS", 1),
		OfframpSkipTxVerify:  getEnv("OFFRAMP_SKIP_TX_VERIFY", "") == "true",
		OfframpIdrPerUSDC:    toFloatEnv("OFFRAMP_IDR_PER_USDC", 16000),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func required(key string) string {
	v := os.Getenv(key)
	if v == "" {
		panic("required env var not set: " + key)
	}
	return v
}

func toIntEnv(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func toFloatEnv(key string, fallback float64) float64 {
	if v := os.Getenv(key); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return fallback
}

// SolanaRPCURL returns Validation Cloud RPC when set, otherwise RPC_SOLANA_URL.
func (c *Config) SolanaRPCURL() string {
	if c.ValidationCloudRPCURL != "" {
		return c.ValidationCloudRPCURL
	}
	return c.RPCSolanaURL
}
package config

import (
	"fmt"

	"github.com/PerrySmithMoss/digestify/internal/env"
)

const (
	DefaultAppEnv        = "development"
	DefaultAppHost       = "localhost"
	DefaultAppPort       = "5570"
	DefaultAppClient     = "http://localhost:3000"
	DefaultDBPort        = "5432"
	DefaultDBUser        = "admin"
	DefaultDBPassword    = "adminpassword"
	DefaultDBName        = "digestify"
	DefaultRedisAddr     = "localhost:6379"
	DefaultRedisPassword = "adminpassword"
	DefaultRedisDB       = 0
	DefaultMqDsn         = "amqp://root:root@localhost:5672/"
	DefaultTokenSecret   = "example"
)

type AppConfig struct {
	AppEnv       string
	AppPort      string
	AppHost      string
	AppClientUrl string
}

type CorsConfig struct {
	AllowedOrigins   []string
	AllowedMethods   []string
	AllowedHeaders   []string
	AllowCredentials bool
}

type DBConfig struct {
	DBHost               string
	DBPort               string
	DBUser               string
	DBPassword           string
	DBName               string
	DBMaxOpenConnections int
	DBMaxIdleConnections int
	DBMaxIdleTime        string
	DBSslMode            string
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

func (db DBConfig) DSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s/%s?sslmode=%s",
		db.DBUser, db.DBPassword, db.DBHost, db.DBName, db.DBSslMode,
	)
}

type MQConfig struct {
	DSN string
}

type TokenClaimsConfig struct {
	Secret string
	Iss    string
	Exp    string
}

type TokenConfig struct {
	AccessToken  TokenClaimsConfig
	RefreshToken TokenClaimsConfig
}

type OAuthConfig struct {
	AuthStateToken     string
	GoogleClientID     string
	GoogleClientSecret string
	GithubClientID     string
	GithubClientSecret string
	XClientID          string
	XClientSecret      string
}

type Deepgram struct {
	APIKey string
}

type Gemini struct {
	APIKey string
}

type Auth struct {
	Token TokenConfig
	OAuth OAuthConfig
}

type Config struct {
	App      AppConfig
	DB       DBConfig
	Redis    RedisConfig
	MQ       MQConfig
	Auth     Auth
	Cors     CorsConfig
	Deepgram Deepgram
	Gemini   Gemini
}

func Load() *Config {
	appConfig := AppConfig{
		AppEnv:       env.GetEnv("APP_ENV", DefaultAppEnv),
		AppHost:      env.GetEnv("APP_HOST", DefaultAppHost),
		AppPort:      env.GetEnv("APP_PORT", DefaultAppPort),
		AppClientUrl: env.GetEnv("APP_CLIENT_URL", DefaultAppClient),
	}

	return &Config{
		App: appConfig,
		DB: DBConfig{
			DBHost:               env.GetEnv("DB_HOST", DefaultAppHost),
			DBPort:               env.GetEnv("DB_PORT", DefaultDBPort),
			DBUser:               env.GetEnv("DB_USER", DefaultDBUser),
			DBPassword:           env.GetEnv("DB_PASSWORD", DefaultDBPassword),
			DBName:               env.GetEnv("DB_NAME", DefaultDBName),
			DBMaxOpenConnections: env.GetEnvAsInt("DB_MAX_OPEN_CONNS", 30),
			DBMaxIdleConnections: env.GetEnvAsInt("DB_MAX_IDLE_CONNS", 30),
			DBMaxIdleTime:        env.GetEnv("DB_MAX_IDLE_TIME", "15m"),
			DBSslMode:            env.GetEnv("DB_SSL_ENABLED", "disable"),
		},
		Redis: RedisConfig{
			Addr:     env.GetEnv("REDIS_ADDR", DefaultRedisAddr),
			Password: env.GetEnv("REDIS_PASSWORD", DefaultRedisPassword),
			DB:       env.GetEnvAsInt("REDIS_DB", DefaultRedisDB),
		},
		MQ: MQConfig{
			DSN: env.GetEnv("MQ_DSN", DefaultMqDsn),
		},
		Cors: CorsConfig{
			AllowedOrigins:   env.GetEnvAsSlice("CORS_ALLOWED_ORIGINS", []string{"http://localhost:3000"}),
			AllowedMethods:   env.GetEnvAsSlice("CORS_ALLOWED_METHODS", []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}),
			AllowedHeaders:   env.GetEnvAsSlice("CORS_ALLOWED_HEADERS", []string{"Accept", "Authorization", "Content-Type"}),
			AllowCredentials: env.GetEnvAsBool("CORS_ALLOW_CREDENTIALS", true),
		},
		Deepgram: Deepgram{
			APIKey: env.GetEnvOrError("DEEPGRAM_API_KEY"),
		},
		Gemini: Gemini{
			APIKey: env.GetEnvOrError("GEMINI_API_KEY"),
		},
		// OpenAIAPIKey:    env.GetEnv("OPENAI_API_KEY", ""),
		// TODO:
		//      Redis:        ,
		// StoragePath:     env.GetEnv("STORAGE_PATH", "./uploads"),
		// MaxFileSize:     1024 * 1024 * 100, // 100MB
		// WorkerPoolSize:  env.GetEnvAsInt("WORKER_POOL_SIZE", 5),
		// Auth: Auth{
		// 	Token: TokenConfig{
		// 		AccessToken: TokenClaimsConfig{
		// 			Secret: env.GetEnv("ACCESS_TOKEN_SECRET", DefaultTokenSecret),
		// 			Iss:    issuer,
		// 			Exp:    env.GetEnv("ACCESS_TOKEN_TTL", "15m"), // 15 mins
		// 		},
		// 		RefreshToken: TokenClaimsConfig{
		// 			Secret: env.GetEnv("REFRESH_TOKEN_SECRET", DefaultTokenSecret),
		// 			Iss:    issuer,
		// 			Exp:    env.GetEnv("REFRESH_TOKEN_TTL", "7d"), // 7 days
		// 		},
		// 	},
		// 	OAuth: OAuthConfig{
		// 		AuthStateToken:     env.GetEnv("OAUTH_STATE_TOKEN", "random_state"),
		// 		GoogleClientID:     env.GetEnvOrError("GOOGLE_CLIENT_ID"),
		// 		GoogleClientSecret: env.GetEnvOrError("GOOGLE_CLIENT_SECRET"),
		// 		GithubClientID:     env.GetEnvOrError("GITHUB_CLIENT_ID"),
		// 		GithubClientSecret: env.GetEnvOrError("GITHUB_CLIENT_SECRET"),
		// 		XClientID:          env.GetEnvOrError("X_CLIENT_ID"),
		// 		XClientSecret:      env.GetEnvOrError("X_CLIENT_SECRET"),
		// 	},
		// },
	}
}

// useful for generating JWT issuer
func generateIssuer(appConfig AppConfig) string {
	if appConfig.AppEnv == "production" {
		return "https://" + appConfig.AppHost
	}
	return "http://" + appConfig.AppHost + ":" + appConfig.AppPort
}

package main

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/chronowheel/gateway/internal/api"
	"github.com/chronowheel/gateway/internal/api/middleware"
	"github.com/chronowheel/gateway/internal/auth"
	"github.com/chronowheel/gateway/internal/service"
	"github.com/chronowheel/gateway/web"
	"github.com/knadh/koanf/providers/env/v2"
	"github.com/knadh/koanf/providers/posflag"
	"github.com/knadh/koanf/v2"
	"github.com/lib/pq"
	_ "github.com/lib/pq"
	"github.com/spf13/pflag"
)

var (
	//go:embed splash.txt
	splash string
)

type Config struct {
	HTTP struct {
		Listen struct {
			Address string `koanf:"address"`
		} `koanf:"listen"`
	} `koanf:"http"`
	DB struct {
		Host     string `koanf:"host"`
		Port     uint16 `koanf:"port"`
		User     string `koanf:"user"`
		Password string `koanf:"password"`
		Name     string `koanf:"name"`
		SSLMode  string `koanf:"sslmode"`
	} `koanf:"db"`
	JWT struct {
		PublicKeyPath  string `koanf:"pubkey"`
		PrivateKeyPath string `koanf:"privkey"`
	} `koanf:"jwt"`
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	k := koanf.New(".")

	f := pflag.NewFlagSet("config", pflag.ContinueOnError)
	f.String("http-listen-address", ":1323", "HTTP listen address")
	f.String("db-host", "localhost", "Database host")
	f.Uint16("db-port", 5431, "Database port")
	f.String("db-user", "yugabyte", "Database user")
	f.String("db-password", "yugabyte", "Database password")
	f.String("db-name", "yugabyte", "Database name")
	f.String("db-sslmode", "disable", "Database SSL mode")
	f.String("jwt-pubkey", "public.pem", "Path to a PEM-encoded public key file")
	f.String("jwt-privkey", "private.pem", "Path to a PEM-encoded private key file")

	if err := f.Parse(os.Args[1:]); err != nil {
		logger.Error("Failed to parse flags", "error", err)
		os.Exit(1)
	}

	if err := k.Load(posflag.Provider(f, "-", k), nil); err != nil {
		logger.Error("Failed to load flags config", "error", err)
		os.Exit(1)
	}

	if err := k.Load(env.Provider(".", env.Opt{
		Prefix: "GATEWAY_",
		TransformFunc: func(k, v string) (string, any) {
			k = strings.ReplaceAll(strings.ToLower(strings.TrimPrefix(k, "GATEWAY_")), "_", ".")

			if strings.Contains(v, " ") {
				return k, strings.Split(v, " ")
			}

			return k, v
		},
	}), nil); err != nil {
		logger.Error("Failed to load env config", "error", err)
		os.Exit(1)
	}

	var cfg Config
	if err := k.Unmarshal("", &cfg); err != nil {
		logger.Error("Failed to unmarshal config", "error", err)
		os.Exit(1)
	}

	dbCfg, err := pq.NewConnectorConfig(pq.Config{
		Host:     cfg.DB.Host,
		Port:     cfg.DB.Port,
		User:     cfg.DB.User,
		Password: cfg.DB.Password,
		Database: cfg.DB.Name,
		SSLMode:  pq.SSLMode(cfg.DB.SSLMode),
	})
	if err != nil {
		logger.Error("Failed to connect setup database connector", "error", err)
		os.Exit(1)
	}

	db := sql.OpenDB(dbCfg)
	db.SetConnMaxLifetime(30 * time.Second)
	db.SetMaxIdleConns(50)
	db.SetMaxOpenConns(50)

	lv, err := auth.NewLocalValidator(cfg.JWT.PublicKeyPath)
	if err != nil {
		logger.Error("Error creating local token validator", "error", err)
		os.Exit(1)
	}

	ti, err := auth.NewTokenIssuer(cfg.JWT.PrivateKeyPath, "gateway")
	if err != nil {
		logger.Error("Error creating token issuer", "error", err)
		os.Exit(1)
	}

	jws, err := middleware.JWSVerification(lv, logger)
	if err != nil {
		logger.Error("Error creating middleware", "error", err)
		os.Exit(1)
	}

	strictHandler := api.NewStrictHandler(&api.StrictServer{
		AuthSvc: &service.AuthImpl{
			DB:          db,
			TokenIssuer: ti,
		},
		ProjectSvc: &service.ProjectsImpl{
			DB: db,
		},
		HeartbeatsSvc: &service.HeartbeatsImpl{
			DB: db,
		},
	}, nil)

	requestLogger := middleware.RequestLogger(logger)

	swagger, err := api.GetSwagger()
	if err != nil {
		logger.Error("Error loading swagger spec", "error", err)
		os.Exit(1)
	}

	mainMux := http.NewServeMux()

	mainMux.HandleFunc("GET /swagger.json", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(swagger); err != nil {
			logger.Error("Error encoding swagger spec", "error", err)
		}
	})

	mainMux.HandleFunc("GET /docs", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")

		if _, err := w.Write(web.SwaggerUI); err != nil {
			logger.Error("Error encoding swagger spec", "error", err)
		}
	})

	mainMux.Handle("/v1/", http.StripPrefix("/v1", jws(api.HandlerFromMux(strictHandler, http.NewServeMux()))))

	server := http.Server{
		Addr:              cfg.HTTP.Listen.Address,
		Handler:           requestLogger(mainMux),
		ReadTimeout:       5 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			logger.Error("HTTP server error", "error", err)
		}
	}()

	fmt.Println(splash)
	logger.Info("Started HTTP server", "address", cfg.HTTP.Listen.Address)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Error("HTTP shutdown error", "error", err)
	}
}

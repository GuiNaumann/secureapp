package main

import (
	"database/sql"
	_ "github.com/lib/pq"
	"log"
	"os"
	"time"

	"secureapp/internal/config"
	"secureapp/internal/http"
	"secureapp/internal/logger"
	"secureapp/internal/repository"
	"secureapp/internal/security"
	"secureapp/internal/service"
	"secureapp/internal/storage"
)

func main() {
	// TODO: lê config
	cfg, err := config.Load("settings.toml")
	if err != nil {
		log.Fatal(err)
	}

	// TODO: inicializa logs
	err = logger.InitLog(cfg.Path.LogsRootPath)
	if err != nil {
		log.Fatal(err)
	}

	// TODO: garante que a pasta do storage existe
	err = os.MkdirAll(cfg.Path.FileServerRootPath, 0755)
	if err != nil {
		log.Fatal(err)
	}

	// TODO: abre conexão com DB
	sqlDB, err := sql.Open("postgres", cfg.Database.DATABASE_URL)
	if err != nil {
		log.Fatal(err)
	}
	defer sqlDB.Close()

	// TODO: testa DB
	if err = sqlDB.Ping(); err != nil {
		log.Fatal(err)
	}

	// TODO: inicializa storage
	store := storage.New(cfg.Path.FileServerRootPath)

	// TODO: repositórios
	userRepo := repository.NewUserRepo(sqlDB)
	docRepo := repository.NewDocumentRepo(sqlDB)

	// TODO: serviços
	authSvc := service.NewAuthService(userRepo, cfg.Security.JWT_SECRET)
	docSvc := service.NewDocumentService(docRepo, store)

	// TODO: brute-store global (maxAttempts, blockDuration)
	brute := security.NewBruteStore(5, 10*time.Minute)

	// TODO: cria router com brute force + logs + jwt + crud
	r := http.NewRouterWithBrute(cfg, authSvc, docSvc, brute)

	// TODO: inicia servidor
	log.Fatal(r.Run(cfg.Domain))
}

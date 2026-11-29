package main

import (
	"fmt"
	"os"
	"template/config"
	"template/model"
	"template/router"

	"github.com/gin-gonic/gin"
)

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	_, logCloser, err := config.InitLogger(cfg)
	if err != nil {
		return fmt.Errorf("init logger: %w", err)
	}
	logClosed := false
	closeLog := func() error {
		if logClosed || logCloser == nil {
			return nil
		}
		logClosed = true
		return logCloser.Close()
	}
	defer func() {
		if !logClosed {
			_ = closeLog()
		}
	}()

	if err := config.InitValidator(cfg); err != nil {
		return fmt.Errorf("init validator: %w", err)
	}

	db, err := model.Open(cfg)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}

	dbClosed := false
	closeDB := func() error {
		if dbClosed {
			return nil
		}
		dbClosed = true
		return model.Close(db)
	}
	defer func() {
		if !dbClosed {
			if closeErr := closeDB(); closeErr != nil {
				fmt.Fprintf(os.Stderr, "close database error: %v\n", closeErr)
			}
		}
	}()

	if !cfg.AppProd {
		if err := model.AutoMigrate(db); err != nil {
			return fmt.Errorf("auto migrate: %w", err)
		}
	}

	gin.SetMode(cfg.AppMode)
	srv, err := router.NewServer(cfg, db)
	if err != nil {
		return fmt.Errorf("init server: %w", err)
	}

	return srv.ListenAndServe()
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "server exited with error: %v\n", err)
		os.Exit(1)
	}
}

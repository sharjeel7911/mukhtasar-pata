package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/sharjeel7911/mukhtasar-pata/internal/config"
	"github.com/sharjeel7911/mukhtasar-pata/internal/server"
	"github.com/sharjeel7911/mukhtasar-pata/internal/store"
)

/*
	====================================================================================================
*/

func main() {
	// fmt.Println("hello mukhtasar pata")

	config := config.DefaultConfig()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	store := store.NewStore()
	server := server.NewServer(store, config, logger)

	logger.Info("Starting server", "address", config.Address, "base_url", config.BaseURL)

	if err := http.ListenAndServe(config.Address, server.Routes()); err != nil {
		logger.Error("Failed to start server", "error", err)
		os.Exit(1)
	}
}

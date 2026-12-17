package main

import (
	"flag"
	"log"
	"log/slog"
	"os"
)

const version = "1.0.0"

type config struct {
	port int
	env  string
}

type application struct {
	config config
	logger *slog.Logger
}

func main() {
	portPtr := flag.Int("port", 4000, "Server initial port")
	envPtr := flag.String("env", "development", "System Environment")

	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))

	configPtr := &config{
		port: *portPtr,
		env:  *envPtr,
	}

	appPtr := &application{
		config: *configPtr,
		logger: logger,
	}

	server := appPtr.getServer()
	logger.Info("Starting server", "port", appPtr.config.port, "env", appPtr.config.env)
	log.Fatal(server.ListenAndServe())

}

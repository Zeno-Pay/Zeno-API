package main

import (
	"github.com/sammyklan3/zeno/internal/chain"
	"github.com/sammyklan3/zeno/internal/config"
	"github.com/sammyklan3/zeno/internal/server"
	"github.com/sammyklan3/zeno/internal/db"
)

func main() {
	cfg := config.Load()

	// Connect to Postgres
	db.Connect(cfg.DatabaseURL)
	db.AutoMigrate()

	repos := db.NewRepositories(db.Get())

	// Start Base Mainnet Listener
	baseCfg := chain.DefaultBaseConfig()
	mainClient := chain.NewClient(baseCfg.MainnetRPC)
	mainListener := chain.NewBaseListener(mainClient, repos, false, baseCfg)
	mainListener.Start()

	// Start Base Testnet Listener
	testClient := chain.NewClient(baseCfg.TestnetRPC)
	testListener := chain.NewBaseListener(testClient, repos, true, baseCfg)
	testListener.Start()

	// Start the server
	server.Start(cfg, repos)
}

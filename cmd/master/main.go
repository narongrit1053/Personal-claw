package main

import (
	"log"

	"gravityclaw/internal/agent/master"
	"gravityclaw/internal/config"
)

func main() {
	log.Println("Gravity Claw Level 1: Initializing...")

	// 1. Load configuration
	cfg := config.Load()
	if cfg.MasterBotToken == "" {
		log.Fatal("Cannot start without a Master Bot Token. Please set TELEGRAM_MASTER_BOT_TOKEN.")
	}

	// 2. Initialize the Master Agent
	masterAgent, err := master.NewMasterAgent(cfg.MasterBotToken)
	if err != nil {
		log.Fatalf("Failed to initialize Master Agent: %v", err)
	}

	// 3. Start the Master Agent loop
	log.Println("Gravity Claw Master Agent initialized. Entering main loop.")
	masterAgent.Start()
}

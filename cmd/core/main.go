package main

import (
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"gravityclaw/internal/agent/assistant"
	"gravityclaw/internal/agent/master"
	"gravityclaw/internal/agent/trader"
	"gravityclaw/internal/config"
	"gravityclaw/pkg/bus"
	"gravityclaw/pkg/notion"
	"gravityclaw/pkg/scraper"
)

func main() {
	log.Println("Gravity Claw Level 2: Initializing Core System...")

	cfg := config.Load()
	if cfg.MasterBotToken == "" {
		log.Fatal("FATAL: Master Bot Token missing.")
	}

	// 1. Initialize Event Bus for Inter-Agent Communication
	eventBus := bus.NewEventBus()
	
	// Initialize Intrinsic Skills (Dependencies)
	notionClient := notion.NewClient(cfg.NotionAPIKey)
	webScraper := scraper.NewScraper(cfg.ChromePath)

	var wg sync.WaitGroup

	// 2. Initialize Master Agent
	masterAgent, err := master.NewMasterAgent(cfg.MasterBotToken, eventBus)
	if err != nil {
		log.Fatalf("Failed to initialize Master Agent: %v", err)
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		masterAgent.Start()
	}()

	// 3. Initialize Trader (Optional, based on Token)
	if cfg.TraderBotToken != "" {
		traderAgent, err := trader.NewTraderAgent(cfg.TraderBotToken, eventBus, webScraper)
		if err != nil {
			log.Printf("Failed to init Trader: %v", err)
		} else {
			wg.Add(1)
			go func() {
				defer wg.Done()
				traderAgent.Start()
			}()
		}
	}

	// 4. Initialize Assistant (Optional, based on Token)
	if cfg.AssistantBotToken != "" {
		assistantAgent, err := assistant.NewAssistantAgent(cfg.AssistantBotToken, eventBus, notionClient)
		if err != nil {
			log.Printf("Failed to init Assistant: %v", err)
		} else {
			wg.Add(1)
			go func() {
				defer wg.Done()
				assistantAgent.Start()
			}()
		}
	}

	// Wait for termination signal
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	<-c

	log.Println("\nShutting down Gravity Claw Core gracefully...")
}

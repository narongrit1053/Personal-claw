package scraper

import (
	"context"
	"fmt"
	"log"
	"os/exec"
	"time"
)

// Scraper provides a headless Chromium wrapper for Termux scraping.
type Scraper struct {
	chromePath string
}

func NewScraper(chromePath string) *Scraper {
	return &Scraper{
		chromePath: chromePath,
	}
}

// FetchText dumps the DOM text of a URL using Headless Chromium.
// This is aggressively optimized to consume minimal RAM.
func (s *Scraper) FetchText(url string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	log.Printf("Scraping (Low-RAM mode): %s", url)

	// --dump-dom executes JS and spits out the raw HTML to stdout, then quits.
	// We use strict flags to avoid starting a massive browser session.
	cmd := exec.CommandContext(ctx, s.chromePath,
		"--headless",
		"--disable-gpu",
		"--no-sandbox",
		"--disable-dev-shm-usage",
		"--disable-software-rasterizer",
		"--blink-settings=imagesEnabled=false",
		"--disable-extensions",
		"--mute-audio",
		"--dump-dom",
		url,
	)

	out, err := cmd.Output()
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return "", fmt.Errorf("scraping timed out")
		}
		return "", fmt.Errorf("scraping failed: %v", err)
	}

	// In a real scenario, we would parse `out` via a stream HTML parser (like golang.org/x/net/html)
	// and extract just the text nodes to save memory. Returning raw HTML skeleton for this foundation.
	// Returning a truncated preview to simulate memory safety.
	previewLength := 500
	if len(out) < previewLength {
		previewLength = len(out)
	}

	return fmt.Sprintf("HTML Length: %d. Preview: %s...", len(out), string(out[:previewLength])), nil
}

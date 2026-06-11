# GoldDigger

A web scraper that hunts down used business laptops from Sri Lankan stores. Built for students, enthusiasts, and anyone tired of overpriced plastic garbage.

## Why This Exists

Most new laptops under $800 are mediocre plastic garbage that breaks in 2 years. Meanwhile, used ThinkPads, Latitudes, and EliteBooks from 3-5 years ago offer:
- Metal chassis that don't flex
- Keyboards you can actually type on  
- Repairable designs (replaceable batteries, RAM, SSDs)
- Better build quality than $1000+ consumer laptops

This tool tracks deals from local Sri Lankan stores so you don't have to manually check multiple sites.

## Tech Stack

- **Go 1.21** - Fast, simple, compiled
- **Colly** - Lightweight web scraping framework
- **GitHub Actions** - Automated scraping twice a week

## Project Structure

```
golddigger/
├── main.go                      # Entry point, shared utilities
├── scraper_lapshop.go          # Lapshop.lk scraper
├── scraper_mdcomputers.go      # MDComputers.lk scraper
├── scraper_*.go                # Add new scrapers here
├── go.mod, go.sum              # Dependencies
├── .github/workflows/
│   └── scrape.yml              # Mon/Fri automation
├── README.md                   # Generated laptop table
└── NOTES.md                     # This file
```

## Adding a New Scraper

1. Create `scraper_<site>.go`:

```go
package main

import (
	"strings"
	"time"
	"github.com/gocolly/colly/v2"
)

type ExampleScraper struct{}

func NewExampleScraper() *ExampleScraper {
	return &ExampleScraper{}
}

func (s *ExampleScraper) Name() string {
	return "example.com"
}

func (s *ExampleScraper) Scrape() ([]Laptop, error) {
	var laptops []Laptop
	
	c := colly.NewCollector(
		colly.UserAgent("Mozilla/5.0..."),
		colly.AllowedDomains("example.com"),
	)
	c.Limit(&colly.LimitRule{
		DomainGlob: "*example.com",
		Parallelism: 1,
		Delay: 2 * time.Second,
	})
	
	c.OnHTML(".product", func(e *colly.HTMLElement) {
		laptops = append(laptops, Laptop{
			Name:   strings.TrimSpace(e.ChildText(".name")),
			Brand:  extractBrand(e.ChildText(".name")),
			Price:  extractPrice(e.ChildText(".price")),
			Link:   e.ChildAttr("a", "href"),
			Source: s.Name(),
			Specs:  "", // Optional: parse specs if available
		})
	})
	
	c.Visit("https://example.com/laptops")
	return laptops, nil
}
```

2. Register in `main.go`:

```go
scrapers := []Scraper{
	NewLapshopScraper(),
	NewMDComputersScraper(),
	NewExampleScraper(), // Add here
}
```

3. Run: `go run .`

## Shared Utilities

All scrapers can use these functions from `main.go`:

- `extractPrice(string) int` - Parse price text to integer
- `extractBrand(string) string` - Extract brand from product name
- `dedupe([]Laptop) []Laptop` - Remove duplicates
- `formatPrice(int) string` - Format with commas (e.g., 59000 → "59,000")
- `writeMarkdown([]Laptop, string)` - Generate README.md

## Local Development

```bash
go mod tidy
go run .
```

## Automation

GitHub Actions runs the scraper every Monday and Friday at midnight UTC. The README.md is automatically updated and committed.

## Sources Currently Tracked

- [lapshop.lk](https://www.lapshop.lk) - Pre-owned laptops, good ThinkPad selection
- [mdcomputers.lk](https://mdcomputers.lk) - Used business laptops

## Contributing

Found a store with good deals? PRs welcome. Just follow the scraper pattern above.

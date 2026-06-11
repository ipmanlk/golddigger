package main

import (
	"strings"
	"time"

	"github.com/gocolly/colly/v2"
)

type LapshopScraper struct{}

func NewLapshopScraper() *LapshopScraper {
	return &LapshopScraper{}
}

func (s *LapshopScraper) Name() string {
	return "lapshop.lk"
}

func (s *LapshopScraper) Scrape() ([]Laptop, error) {
	var laptops []Laptop
	baseURL := "https://www.lapshop.lk"

	c := colly.NewCollector(
		colly.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36"),
		colly.AllowedDomains("www.lapshop.lk", "lapshop.lk"),
	)
	c.Limit(&colly.LimitRule{
		DomainGlob:  "*lapshop.lk",
		Parallelism: 1,
		Delay:       2 * time.Second,
	})

	c.OnHTML("article.list-product", func(e *colly.HTMLElement) {
		// Skip out of stock items
		if strings.Contains(strings.ToLower(e.Text), "out of stock") ||
			strings.Contains(strings.ToLower(e.Text), "sold out") ||
			e.ChildAttr(".add-to-link a", "disabled") != "" {
			return
		}

		name := strings.TrimSpace(e.ChildText(".inner-link span"))
		if name == "" {
			name = strings.TrimSpace(e.ChildText("h2 a"))
		}

		brand := extractBrand(name)

		link := e.ChildAttr("a", "href")
		if !strings.HasPrefix(link, "http") {
			link = baseURL + "/" + strings.TrimPrefix(link, "/")
		}

		laptops = append(laptops, Laptop{
			Name:   name,
			Brand:  brand,
			Price:  extractPrice(e.ChildText(".current-price")),
			Link:   link,
			Source: s.Name(),
		})
	})

	urls := []string{
		baseURL + "/pre-owned-laptops",
		baseURL + "/pre-owned-laptops?_pgn=1&orderby=3",
	}

	for _, url := range urls {
		c.Visit(url)
		time.Sleep(3 * time.Second)
	}

	return laptops, nil
}

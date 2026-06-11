package main

import (
	"strings"
	"time"

	"github.com/gocolly/colly/v2"
)

type MDComputersScraper struct{}

func NewMDComputersScraper() *MDComputersScraper {
	return &MDComputersScraper{}
}

func (s *MDComputersScraper) Name() string {
	return "mdcomputers.lk"
}

func (s *MDComputersScraper) Scrape() ([]Laptop, error) {
	var laptops []Laptop
	baseURL := "https://mdcomputers.lk"

	c := colly.NewCollector(
		colly.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36"),
		colly.AllowedDomains("mdcomputers.lk", "www.mdcomputers.lk"),
	)
	c.Limit(&colly.LimitRule{
		DomainGlob:  "*mdcomputers.lk",
		Parallelism: 1,
		Delay:       2 * time.Second,
	})

	c.OnHTML("li.product", func(e *colly.HTMLElement) {
		// Skip out of stock items - check for common out of stock indicators
		if strings.Contains(strings.ToLower(e.Text), "out of stock") ||
			strings.Contains(strings.ToLower(e.Text), "sold out") ||
			strings.Contains(strings.ToLower(e.Text), "unavailable") ||
			e.ChildText(".out-of-stock") != "" {
			return
		}

		name := ""
		e.ForEachWithBreak(".woo-loop-product__title a", func(i int, el *colly.HTMLElement) bool {
			if i == 0 {
				name = strings.TrimSpace(el.Text)
			}
			return i == 0
		})

		brand := extractBrand(name)

		priceText := ""
		e.ForEachWithBreak(".price ins .woocommerce-Price-amount bdi", func(i int, el *colly.HTMLElement) bool {
			if i == 0 {
				priceText = strings.TrimSpace(el.Text)
			}
			return i == 0
		})
		if priceText == "" {
			e.ForEachWithBreak(".price .woocommerce-Price-amount bdi", func(i int, el *colly.HTMLElement) bool {
				if i == 0 {
					priceText = strings.TrimSpace(el.Text)
				}
				return i == 0
			})
		}

		link := e.ChildAttr(".woo-loop-product__title a", "href")

		laptops = append(laptops, Laptop{
			Name:   name,
			Brand:  brand,
			Price:  extractPrice(priceText),
			Link:   link,
			Source: s.Name(),
		})
	})

	urls := []string{
		baseURL + "/product-category/laptop/used-laptop/",
		baseURL + "/product-category/laptop/used-laptop/page/2/",
		baseURL + "/product-category/laptop/used-laptop/page/3/",
		baseURL + "/product-category/laptop/used-laptop/page/4/",
	}

	for _, url := range urls {
		c.Visit(url)
		time.Sleep(3 * time.Second)
	}

	return laptops, nil
}

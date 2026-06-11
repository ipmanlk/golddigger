package main

import (
	"fmt"
	"log"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Laptop struct {
	Name   string
	Brand  string
	Price  int
	Link   string
	Source string
}

type Scraper interface {
	Name() string
	Scrape() ([]Laptop, error)
}

var priceRegex = regexp.MustCompile(`[\d,]+`)

func main() {
	scrapers := []Scraper{
		NewLapshopScraper(),
		NewMDComputersScraper(),
	}

	var all []Laptop
	for _, s := range scrapers {
		laptops, err := s.Scrape()
		if err != nil {
			log.Printf("Error scraping %s: %v", s.Name(), err)
			continue
		}
		all = append(all, laptops...)
		log.Printf("Scraped %d from %s", len(laptops), s.Name())
		time.Sleep(5 * time.Second)
	}

	all = dedupe(all)
	sort.Slice(all, func(i, j int) bool { return all[i].Price < all[j].Price })

	writeMarkdown(all, "README.md")
	log.Printf("Total: %d laptops", len(all))
}

func extractPrice(s string) int {
	if s == "" {
		return 0
	}
	
	// Remove currency symbols and whitespace
	s = strings.ReplaceAll(s, "රු", "")
	s = strings.ReplaceAll(s, "Rs:", "")
	s = strings.ReplaceAll(s, "Rs", "")
	s = strings.ReplaceAll(s, ".00", "")
	s = strings.TrimSpace(s)
	
	// Find number pattern like "59,000" or "69000"
	re := regexp.MustCompile(`[\d,]+`)
	m := re.FindString(s)
	if m == "" {
		return 0
	}
	
	priceStr := strings.ReplaceAll(m, ",", "")
	v, _ := strconv.Atoi(priceStr)
	
	return v
}

func extractBrand(name string) string {
	lower := strings.ToLower(name)
	switch {
	case strings.Contains(lower, "thinkpad"):
		// ThinkPad is a Lenovo product line
		return "Lenovo"
	case strings.Contains(lower, "dell"):
		return "Dell"
	case strings.Contains(lower, "lenovo"):
		return "Lenovo"
	case strings.Contains(lower, "elitebook") || strings.Contains(lower, "probook"):
		return "HP"
	case strings.Contains(lower, "hp"):
		return "HP"
	}
	return ""
}

func isThinkPad(name string) bool {
	lower := strings.ToLower(name)
	// Handle common typos: ThikPad, ThinkpPad, etc
	return strings.Contains(lower, "thinkpad") || 
	       strings.Contains(lower, "thikpad") || 
	       strings.Contains(lower, "think pad") ||
	       strings.Contains(lower, "thik pad") ||
	       strings.Contains(lower, "t490") ||
	       strings.Contains(lower, "t480") ||
	       strings.Contains(lower, "t470") ||
	       strings.Contains(lower, "t460") ||
	       strings.Contains(lower, "t450") ||
	       strings.Contains(lower, "t440") ||
	       strings.Contains(lower, "x1 carbon") ||
	       strings.Contains(lower, "x390") ||
	       strings.Contains(lower, "x280")
}

func extractSpecs(n string) string {
	var specs []string
	l := strings.ToLower(n)

	if strings.Contains(l, "i5") {
		specs = append(specs, "i5")
	} else if strings.Contains(l, "i7") {
		specs = append(specs, "i7")
	} else if strings.Contains(l, "ryzen") {
		specs = append(specs, "Ryzen")
	}

	if g := regexp.MustCompile(`(\d+)(?:th|st|nd|rd)\s*gen`).FindStringSubmatch(l); len(g) > 1 {
		specs = append(specs, g[0])
	}

	if r := regexp.MustCompile(`(\d+)\s*gb\s*ram`).FindStringSubmatch(l); len(r) > 1 {
		specs = append(specs, r[1]+"GB")
	}

	if strings.Contains(l, "ssd") {
		specs = append(specs, "SSD")
	}

	if strings.Contains(l, "nvidia") || strings.Contains(l, "gtx") {
		specs = append(specs, "GPU")
	}

	return strings.Join(specs, ", ")
}

func dedupe(laptops []Laptop) []Laptop {
	seen := make(map[string]bool)
	var u []Laptop
	for _, l := range laptops {
		k := strings.ToLower(strings.TrimSpace(l.Name)) + "_" + strconv.Itoa(l.Price)
		if !seen[k] && l.Price > 0 && l.Name != "" {
			seen[k] = true
			u = append(u, l)
		}
	}
	return u
}

func formatPrice(n int) string {
	s := strconv.Itoa(n)
	if len(s) <= 3 {
		return s + ".00"
	}
	
	// Insert commas every 3 digits from the right
	var parts []string
	for len(s) > 3 {
		parts = append([]string{s[len(s)-3:]}, parts...)
		s = s[:len(s)-3]
	}
	return s + "," + strings.Join(parts, ",") + ".00"
}

func cleanModel(name string) string {
	// Clean up model names - only remove very verbose spec patterns
	// Keep the actual model name + key processor info
	
	// Remove "USED LAPTOP" suffix
	name = regexp.MustCompile(`(?i)\s*USED\s*LAPTOP\s*$`).ReplaceAllString(name, "")
	
	// Replace em-dash and special chars with regular dash/space
	name = regexp.MustCompile(`[–—]`).ReplaceAllString(name, "-")
	name = strings.ReplaceAll(name, "|", " ")
	
	// Clean up extra whitespace
	name = regexp.MustCompile(`\s+`).ReplaceAllString(name, " ")
	
	return strings.TrimSpace(name)
}

func writeMarkdown(laptops []Laptop, file string) {
	f, _ := os.Create(file)
	defer f.Close()

	thinkpadCount := 0
	for _, l := range laptops {
		if isThinkPad(l.Name) {
			thinkpadCount++
		}
	}

	fmt.Fprintf(f, "# Used Laptop Tracker\n\n")
	fmt.Fprintf(f, "A curated list of used business laptops from Sri Lankan stores.\n\n")
	fmt.Fprintf(f, "For students, enthusiasts, and anyone tired of overpriced plastic garbage.\n\n")
	fmt.Fprintf(f, "ThinkPads, Latitudes, EliteBooks - the good stuff that lasts.\n\n")
	fmt.Fprintf(f, "_Last updated: %s_\n\n", time.Now().Format("2006-01-02"))
	
	if len(laptops) == 0 {
		fmt.Fprintf(f, "**No laptops found**\n\n")
		fmt.Fprintf(f, "Check back later or [report an issue](https://github.com/ipmanlk/golddigger/issues).")
		return
	}
	
	fmt.Fprintf(f, "**%d laptops** (%d ThinkPads) | Rs. %s - Rs. %s\n\n", len(laptops), thinkpadCount, formatPrice(laptops[0].Price), formatPrice(laptops[len(laptops)-1].Price))
	fmt.Fprintf(f, "| # | Model | Brand | Price | Store |\n")
	fmt.Fprintf(f, "|---|-------|-------|-------|-------|\n")

	for i, l := range laptops {
		m := cleanModel(l.Name)
		if len(m) > 55 {
			m = m[:52] + "..."
		}
		
		modelCol := strings.ReplaceAll(m, "|", "\\|")
		
		if isThinkPad(l.Name) {
			fmt.Fprintf(f, "| **%d** | **%s** | **%s** | **Rs. %s** | **[%s](%s)** |\n",
				i+1, modelCol, l.Brand, formatPrice(l.Price), l.Source, l.Link)
		} else {
			fmt.Fprintf(f, "| %d | %s | %s | Rs. %s | [%s](%s) |\n",
				i+1, modelCol, l.Brand, formatPrice(l.Price), l.Source, l.Link)
		}
	}

	fmt.Fprintf(f, "\n---\n\n")
	fmt.Fprintf(f, "Auto-updated twice weekly via GitHub Actions | [Add a store](https://github.com/ipmanlk/golddigger/issues)")
}

package main

import (
    "fmt"
    "net/http"
    "os"
    "regexp"
    "strings"

    "golang.org/x/net/html"
)

var (
    // Regex to match vehicle headings like "## 2019 Aston Martin DB11"
    vehicleHeadingRE = regexp.MustCompile(`^##\s*(\d{4}\s+.+)$`)

    // Regex for bid/price lines, e.g., "Final bid: $52,000 USD" or "SOLD: $10,000 USD"
    priceRE = regexp.MustCompile(`(?i)(?:Final bid|SOLD|Price)?:\s*\$([\d,]+)\s*USD`)

    // Section headings to focus on for vehicle parsing
    vehicleSections = map[string]bool{
    "Car of the week": true,
    "The most interesting lots": true,
    "Scam of the week": true,
    "Cars with the most bids": true,
    "Most Expensive Lots SOLD": true,
    "$25 lots": true,
}
)

type Vehicle struct {
    ModelYear   string
    Price       string
    Description string
}

func main() {
    url := "https://digest.autoastat.com/vol-165"

    resp, err := http.Get(url)
    if err != nil {
        fmt.Fprintf(os.Stderr, "Failed to fetch page: %v\n", err)
        os.Exit(1)
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        fmt.Fprintf(os.Stderr, "HTTP error: %d\n", resp.StatusCode)
        os.Exit(1)
    }

    doc, err := html.Parse(resp.Body)
    if err != nil {
        fmt.Fprintf(os.Stderr, "Failed to parse HTML: %v\n", err)
        os.Exit(1)
    }

    // Extract text content (preserving structure somewhat)
    text := extractText(doc)

    lines := strings.Split(text, "\n")
    title := extractTitle(lines)
    date, period := extractDateAndPeriod(lines)

    fmt.Printf("Title: %s\n", title)
    fmt.Printf("Date: %s\n", date)
    fmt.Printf("Period: %s\n", period)
    fmt.Println("\n--- Parsed Vehicles ---\n")

    parseAndPrintVehicles(lines)
}
func extractText(n *html.Node) string {
    var sb strings.Builder
    var f func(*html.Node)
    f = func(n *html.Node) {
        if n.Type == html.TextNode {
            sb.WriteString(strings.TrimSpace(n.Data) + "\n")
        }
        for c := n.FirstChild; c != nil; c = c.NextSibling {
            f(c)
        }
        if n.Type == html.ElementNode && (n.Data == "p" || n.Data == "h2" || n.Data == "div") {
            sb.WriteString("\n")
        }
    }
    f(n)
    return sb.String()
}

func extractTitle(lines []string) string {
    for _, line := range lines {
        line = strings.TrimSpace(line)
        if strings.HasPrefix(line, "autoAstat Weekly Salvage Statistics. Vol 165") {
            return line
        }
    }
    return "Unknown Title"
}

func extractDateAndPeriod(lines []string) (date, period string) {
    for i, line := range lines {
        line = strings.TrimSpace(line)
        if strings.Contains(line, "January") { // e.g., "January 6, 2025"
            date = line
        }
        if i+1 < len(lines) && strings.Contains(line, "December") && strings.Contains(lines[i+1], "2025") {
            period = line // "December 22 - December 28, 2025"
        }
    }
    return date, period
}

func parseAndPrintVehicles(lines []string) {
    var currentSection string
    var vehicles []Vehicle
    var currentVehicle *Vehicle
    inVehicleSection := false

    sectionNumRE := regexp.MustCompile(`^\d+\.\s+`) // e.g., "2. "

    for _, raw := range lines {
        line := strings.TrimSpace(raw)
        if line == "" {
            continue
        }

        // Detect numbered section start (e.g., "2. Car of the week")
        if sectionNumRE.MatchString(line) {
            sectionTitle := sectionNumRE.ReplaceAllString(line, "")
            if vehicleSections[sectionTitle] || strings.Contains(line, "Car of the week") || strings.Contains(line, "interesting lots") {
                if inVehicleSection && len(vehicles) > 0 {
                    fmt.Printf("Section: %s\n", currentSection)
                    printVehicles(vehicles)
                }
                currentSection = line // Keep full, e.g., "2. Car of the week"
                inVehicleSection = true
                vehicles = nil
                currentVehicle = nil
                continue
            } else {
                inVehicleSection = false
            }
        }

        if !inVehicleSection {
            continue
        }

        // New vehicle: lines that look like year + model (or just model if no year obvious)
        if strings.Contains(line, " ") && (strings.HasPrefix(line, "20") || strings.HasPrefix(line, "19") || len(line) > 8) && !strings.Contains(strings.ToLower(line), "bid") && !strings.Contains(strings.ToLower(line), "sold") && !strings.Contains(line, "Auctions") {
            if currentVehicle != nil {
                vehicles = append(vehicles, *currentVehicle)
            }
            currentVehicle = &Vehicle{ModelYear: line}
            continue
        }

        // Price line
        if currentVehicle != nil {
            if matches := priceRE.FindStringSubmatch(line); len(matches) > 1 {
                currentVehicle.Price = "$" + strings.ReplaceAll(matches[1], ",", "") + " USD" // Clean commas if needed
            }
        }

        // Description accumulation
        if currentVehicle != nil && !strings.Contains(strings.ToLower(line), "bid") && !strings.Contains(line, "Auctions") && line != currentVehicle.ModelYear {
            if currentVehicle.Description != "" {
                currentVehicle.Description += " "
            }
            currentVehicle.Description += line
        }
    }

    if inVehicleSection && (len(vehicles) > 0 || currentVehicle != nil) {
        if currentVehicle != nil {
            vehicles = append(vehicles, *currentVehicle)
        }
        fmt.Printf("Section: %s\n", currentSection)
        printVehicles(vehicles)
    }
}

func printVehicles(vehicles []Vehicle) {
    for _, v := range vehicles {
        fmt.Printf("Model: %s\n", v.ModelYear)
        fmt.Printf("Price: %s\n", v.Price)
        fmt.Printf("Description: %s\n", v.Description)
        fmt.Println("---")
    }
    fmt.Println()
}

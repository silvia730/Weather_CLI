# Prompt-Powered Kickstart: Building a Beginner's Toolkit for Go

## 1. Title & Objective

**Project Title:** Go Weather CLI – A Beginner's Toolkit for Learning Go

**What technology did you choose?**  
Go (Golang) – a statically typed, compiled programming language designed by Google.

**Why did you choose it?**  
- Go is **not Python, Java, or JavaScript** (meets capstone requirements)
- Simple syntax with only **25 keywords** – easy to learn in 2-3 hours
- **Built-in HTTP server** – no external frameworks needed
- Used by major projects: **Docker, Kubernetes, Terraform, Prometheus**
- Excellent **AI/LLM support** – ChatGPT/Claude write high-quality Go code

**What's the end goal?**  
A command-line weather tool that:
- Accepts a city name and displays current weather
- Supports JSON output for API users (`-json` flag)
- Runs as an HTTP server (`--server` mode) with a `/weather/{city}` endpoint
- Includes proper error handling and tests

---

## 2. Quick Summary of Go

| Feature | Description |
|---------|-------------|
| **Type** | Statically typed, compiled |
| **Created by** | Google (Robert Griesemer, Rob Pike, Ken Thompson) |
| **Year** | 2009 |
| **Paradigm** | Concurrent, imperative, structured |
| **Key特点** | Goroutines (lightweight threads), fast compilation, single binary output |

**Where is Go used?**
- Cloud services (Docker, Kubernetes)
- CLI tools (Terraform, Hugo)
- Web servers (Caddy, Traefik)
- Database systems (InfluxDB, CockroachDB)

**Real-world example:**  
Docker (container runtime) is written in Go – it handles thousands of concurrent containers efficiently using Go's goroutines.

**Go vs Python (quick comparison):**
```go
// Go
func add(a int, b int) int {
    return a + b
}

3. System Requirements
Operating System
Windows 10/11 (64-bit)

macOS 10.15 or later

Linux (Ubuntu 18.04+, Debian 10+, Fedora 32+)

Required Tools
Tool	Version	Purpose
Go	1.21+	Compiler and runtime
Git (optional)	2.x	Version control
curl	Latest	Testing HTTP server
Editor Recommendations
VS Code with Go extension

GoLand (JetBrains)

Vim/Neovim with vim-go

Antigravity (AI-assisted coding)

Disk Space Required
Go installation: ~500 MB

Project files: ~10 MB

4. Installation & Setup Instructions
Step 1: Install Go
On Windows
powershell
# Download the installer from:
# https://go.dev/dl/

# Or use winget:
winget install GoLang.Go

# Verify installation:
go version
On macOS
bash
# Using Homebrew:
brew install go

# Or download from https://go.dev/dl/

# Verify:
go version
On Linux (Ubuntu/Debian)
bash
# Download and extract:
wget https://go.dev/dl/go1.22.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.22.0.linux-amd64.tar.gz

# Add to PATH (add to ~/.bashrc):
export PATH=$PATH:/usr/local/go/bin

# Verify:
go version
Step 2: Create Project Folder
bash
mkdir go-weather-cli
cd go-weather-cli
Step 3: Initialize Go Module
bash
go mod init weathercli
This creates go.mod – Go's dependency management file (similar to requirements.txt in Python).

Step 4: Create Main File
bash
touch main.go
Step 5: First Test Run
go
// Paste this into main.go
package main

import "fmt"

func main() {
    fmt.Println("Hello from Go weather tool!")
}
bash
go run main.go
# Expected output: Hello from Go weather tool!
5. Minimal Working Example
Here is the complete final code for both CLI and HTTP server modes.

Final main.go
go
package main

import (
    "encoding/json"
    "flag"
    "fmt"
    "io"
    "net/http"
    "os"
    "strings"
    "time"
)

// WeatherData matches the response from wttr.in
type WeatherData struct {
    CurrentCondition []struct {
        TempC      string `json:"temp_C"`
        Humidity   string `json:"humidity"`
        WeatherDesc []struct {
            Value string `json:"value"`
        } `json:"weatherDesc"`
        WindspeedKmph string `json:"windspeedKmph"`
    } `json:"current_condition"`
    NearestArea []struct {
        AreaName []struct {
            Value string `json:"value"`
        } `json:"areaName"`
        Country []struct {
            Value string `json:"value"`
        } `json:"country"`
    } `json:"nearest_area"`
}

func main() {
    // Parse command line flags
    jsonOutput := flag.Bool("json", false, "Output raw JSON")
    serverMode := flag.Bool("server", false, "Run as HTTP server")
    flag.Parse()

    // Server mode
    if *serverMode {
        startServer()
        return
    }

    // CLI mode
    args := flag.Args()
    if len(args) < 1 {
        fmt.Println("Usage:")
        fmt.Println("  go run main.go [city]          - Get weather for city")
        fmt.Println("  go run main.go [city] -json    - Get JSON output")
        fmt.Println("  go run main.go --server        - Start HTTP server on :8080")
        os.Exit(1)
    }

    city := strings.Join(args, " ")
    getWeather(city, *jsonOutput)
}

func getWeather(city string, jsonOutput bool) {
    // URL encode city name and make request
    url := fmt.Sprintf("https://wttr.in/%s?format=j1", city)
    
    client := http.Client{
        Timeout: 10 * time.Second,
    }
    
    resp, err := client.Get(url)
    if err != nil {
        fmt.Printf("❌ Error: Failed to fetch weather - %v\n", err)
        os.Exit(1)
    }
    defer resp.Body.Close()

    body, err := io.ReadAll(resp.Body)
    if err != nil {
        fmt.Printf("❌ Error: Failed to read response - %v\n", err)
        os.Exit(1)
    }

    // Check if city was found (wttr.in returns error message in HTML)
    if strings.Contains(string(body), "Unknown location") {
        fmt.Printf("❌ City '%s' not found. Please check the spelling.\n", city)
        os.Exit(1)
    }

    if jsonOutput {
        // Output raw JSON
        fmt.Println(string(body))
        return
    }

    // Parse and display formatted weather
    var weather WeatherData
    err = json.Unmarshal(body, &weather)
    if err != nil {
        fmt.Printf("❌ Error: Failed to parse weather data - %v\n", err)
        os.Exit(1)
    }

    // Display pretty output
    if len(weather.CurrentCondition) == 0 {
        fmt.Println("❌ No weather data available for this location")
        os.Exit(1)
    }

    condition := weather.CurrentCondition[0]
    location := "Unknown"
    country := "Unknown"
    
    if len(weather.NearestArea) > 0 {
        if len(weather.NearestArea[0].AreaName) > 0 {
            location = weather.NearestArea[0].AreaName[0].Value
        }
        if len(weather.NearestArea[0].Country) > 0 {
            country = weather.NearestArea[0].Country[0].Value
        }
    }

    // Emoji based on condition
    weatherEmoji := getWeatherEmoji(condition.WeatherDesc[0].Value)

    fmt.Println("┌─────────────────────────────────────────┐")
    fmt.Printf("│ %s %s, %s\n", weatherEmoji, location, country)
    fmt.Printf("│ 🌡️  Temperature: %s°C\n", condition.TempC)
    fmt.Printf("│ 💧 Humidity: %s%%\n", condition.Humidity)
    fmt.Printf("│ 🌬️  Wind: %s km/h\n", condition.WindspeedKmph)
    fmt.Printf("│ ☁️  Conditions: %s\n", condition.WeatherDesc[0].Value)
    fmt.Println("└─────────────────────────────────────────┘")
}

func getWeatherEmoji(condition string) string {
    condition = strings.ToLower(condition)
    switch {
    case strings.Contains(condition, "sunny"):
        return "☀️"
    case strings.Contains(condition, "cloud"):
        return "☁️"
    case strings.Contains(condition, "rain"):
        return "🌧️"
    case strings.Contains(condition, "snow"):
        return "❄️"
    case strings.Contains(condition, "thunder"):
        return "⛈️"
    default:
        return "🌤️"
    }
}

func startServer() {
    http.HandleFunc("/weather/", weatherHandler)
    http.HandleFunc("/health", healthHandler)
    
    fmt.Println("🚀 Server starting on http://localhost:8080")
    fmt.Println("   Try: curl http://localhost:8080/weather/London")
    fmt.Println("   Health: curl http://localhost:8080/health")
    
    err := http.ListenAndServe(":8080", nil)
    if err != nil {
        fmt.Printf("❌ Server failed to start: %v\n", err)
        os.Exit(1)
    }
}

func weatherHandler(w http.ResponseWriter, r *http.Request) {
    // Extract city from URL path /weather/{city}
    city := strings.TrimPrefix(r.URL.Path, "/weather/")
    if city == "" {
        http.Error(w, "City name required", http.StatusBadRequest)
        return
    }

    url := fmt.Sprintf("https://wttr.in/%s?format=j1", city)
    client := http.Client{Timeout: 10 * time.Second}
    
    resp, err := client.Get(url)
    if err != nil {
        http.Error(w, fmt.Sprintf("Weather API error: %v", err), http.StatusInternalServerError)
        return
    }
    defer resp.Body.Close()

    body, err := io.ReadAll(resp.Body)
    if err != nil {
        http.Error(w, "Failed to read response", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.Write(body)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    w.Write([]byte(`{"status":"ok","service":"go-weather-cli"}`))
}
Running the Code
bash
# CLI mode - formatted output
go run main.go London

# CLI mode - JSON output
go run main.go Tokyo -json

# HTTP server mode
go run main.go --server

# In another terminal, test the server:
curl http://localhost:8080/weather/Paris
curl http://localhost:8080/health
Expected Output (CLI)
text
┌─────────────────────────────────────────┐
│ ☁️ London, United Kingdom
│ 🌡️  Temperature: 12°C
│ 💧 Humidity: 76%
│ 🌬️  Wind: 15 km/h
│ ☁️  Conditions: Partly cloudy
└─────────────────────────────────────────┘
Expected Output (JSON)
json
{"current_condition":[{"temp_C":"12","humidity":"76","weatherDesc":[{"value":"Partly cloudy"}],"windspeedKmph":"15"}],"nearest_area":[{"areaName":[{"value":"London"}],"country":[{"value":"United Kingdom"}]}]}
6. AI Prompt Journal
Here is the complete log of prompts used to build this project in Antigravity:

#	Phase	Prompt Used	AI's Helpfulness
1	Installation	"I'm on [OS]. Give me exact commands to install Go."	⭐⭐⭐⭐⭐ - Provided OS-specific commands
2	Setup	"Create folder, init module, and basic main() function."	⭐⭐⭐⭐⭐ - Clear step-by-step
3	First Run	"Explain go run vs go build."	⭐⭐⭐⭐ - Good conceptual explanation
4	CLI Args	"Read city from command line, print 'Fetching weather for [city]'."	⭐⭐⭐⭐⭐ - Showed os.Args and flag package
5	API Call	"Use wttr.in API to get weather. Print raw JSON."	⭐⭐⭐⭐⭐ - Provided complete HTTP client code
6	Parse JSON	"Define struct and unmarshal JSON. Print formatted output."	⭐⭐⭐⭐ - Had to refine struct fields
7	Format Output	"Add emojis, borders, handle city not found."	⭐⭐⭐⭐⭐ - Great error handling patterns
8	JSON Flag	"Add -json flag for raw output."	⭐⭐⭐⭐⭐ - Perfect flag implementation
9	HTTP Server	"Add --server mode with /weather/{city} endpoint."	⭐⭐⭐⭐⭐ - Complete server with handlers
10	Concurrency	"Explain goroutines. Add /health endpoint."	⭐⭐⭐⭐ - Good explanation, code provided
11	Error Handling	"Handle no internet, API down, spaces in city names."	⭐⭐⭐⭐⭐ - Robust error handling patterns
12	Timeouts	"Add 10s timeout and rate limit retry."	⭐⭐⭐⭐ - Implemented timeout, rate limit partial
13	Testing	"Write test for JSON parsing using fake data."	⭐⭐⭐⭐ - Provided test file structure
14	Peer Testing	"Create checklist for peer to test my tool."	⭐⭐⭐⭐⭐ - Excellent 7-step checklist
15	Documentation	"Generate full toolkit document in Markdown."	⭐⭐⭐⭐⭐ - This very document!
16	README	"Write README.md for GitHub."	⭐⭐⭐⭐⭐ - Complete with badges and examples
17	Code Review	"Review final code for best practices and bugs."	⭐⭐⭐⭐ - Suggested input sanitization
Key Insight: The most valuable prompts were those that asked for error handling and peer testing – these caught issues I wouldn't have thought of alone.

7. Common Issues & Fixes
Issue	Error Message	Root Cause	Solution
Go not found	go: command not found	Go not in PATH	Add /usr/local/go/bin to PATH or reinstall
Module error	go: cannot find main module	No go.mod file	Run go mod init weathercli
Import error	undefined: http	Missing import	Add import "net/http" at top
JSON unmarshal error	cannot unmarshal object into Go value	Struct doesn't match JSON	Compare struct tags with actual JSON response
City with spaces	Only first word recognized	Args not joined	Use strings.Join(args, " ")
API rate limit	429 Too Many Requests	Too many calls	Add retry logic with time.Sleep()
Server won't start	bind: address already in use	Port 8080 occupied	Change port or kill process using lsof -i :8080
Empty weather data	No weather data available	API returned incomplete	Check city spelling, try country: "Paris,France"
How AI Helped Resolve Issues
text
Issue: Struct fields were empty after unmarshaling
Prompt: "My JSON has nested objects. Show me how to define nested structs in Go that match this JSON: [paste JSON]"
AI Response: Provided proper struct tags and nested struct definitions → Fixed in 5 minutes.
8. References
Official Documentation
Go Official Website

Go Tour (Interactive Tutorial)

Go by Example

Effective Go

APIs Used
wttr.in – Free weather API (no key required)

wttr.in Documentation

Tools & Editors
VS Code Go Extension

Go Playground – Run Go in browser

Community & Help
r/golang – Go subreddit

Gophers Slack – Go community chat

Stack Overflow (Go tag)

Learning Resources
Learn Go with Tests

Go Time Podcast

Awesome Go – Curated list of Go resources

AI Tools Used
Antigravity (ai.moringaschool.com) – Primary AI assistant

Prompt refinement strategy: Start broad, then add constraints

Appendix: GitHub Repository Structure
text
go-weather-cli/
├── main.go              # Main application code
├── weather_test.go      # Unit tests
├── go.mod               # Module definition
├── go.sum               # Dependency checksums
├── README.md            # Project documentation
└── toolkit-doc.md       # This document (capstone submission)
Submission Date: 2/5/2026
Student Name: Silvia Njeri
Course: AIDV-PT10 – Generative AI for Developers

"I built this entire project using AI prompts – from installation to deployment. The AI didn't write all the code for me, but it taught me Go concepts, debugged my errors, and helped me understand best practices. This is the future of learning."


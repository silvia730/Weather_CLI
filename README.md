# 🌤️ Go Weather CLI

> A beginner-friendly command-line weather tool built with Go — learn Go by building something real.

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![Platform](https://img.shields.io/badge/platform-Windows%20%7C%20macOS%20%7C%20Linux-blue)]()

---

## 📖 Table of Contents

- [What is this?](#what-is-this)
- [Features](#features)
- [Quick Start](#quick-start)
- [Installation](#installation)
- [Usage Guide](#usage-guide)
- [Testing](#testing)
- [Project Structure](#project-structure)
- [Built With AI](#built-with-ai)
- [Documentation](#documentation)
- [License](#license)

---

## What is this?

**Go Weather CLI** is a simple but powerful command-line tool that fetches and displays weather information for any city. It was built as a capstone project for the **Moringa AI Generative AI for Developers** course to demonstrate how AI can accelerate learning a new programming language (Go).

**Why Go?**  
- Simple syntax (only 25 keywords)
- Built-in HTTP server
- Compiles to a single binary
- Used by Docker, Kubernetes, and Terraform

---

## ✨ Features

| Mode | What it does |
|------|---------------|
| ☁️ **CLI Mode** | Get weather for any city with beautiful emoji output |
| 📦 **JSON Mode** | Raw JSON output for use in other applications |
| 🚀 **Server Mode** | HTTP server with `/weather/{city}` endpoint |
| ❤️ **Health Check** | `/health` endpoint to verify server status |
| 🛡️ **Error Handling** | Graceful handling of invalid cities, no network, timeouts |

---

## 🚀 Quick Start

```bash
# Clone the repository
git clone https://github.com/yourusername/go-weather-cli.git
cd go-weather-cli

# Get weather for your city
go run main.go "Nairobi"

# Start the HTTP server
go run main.go --server

That's it! No API keys required — it uses the free wttr.in service.

📦 Installation
Prerequisite: Install Go
<details> <summary>Click to expand installation instructions for your OS</summary>
🪟 Windows
powershell
# Using winget (recommended)
winget install GoLang.Go

# Or download from: https://go.dev/dl/
🍎 macOS
bash
# Using Homebrew
brew install go

# Verify installation
go version
🐧 Linux (Ubuntu/Debian)
bash
# Download and extract
wget https://go.dev/dl/go1.22.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.22.0.linux-amd64.tar.gz

# Add to PATH (add to ~/.bashrc)
export PATH=$PATH:/usr/local/go/bin

# Verify
go version
</details>
Clone & Run
bash
# Clone the repository
git clone https://github.com/yourusername/go-weather-cli.git
cd go-weather-cli

# Download dependencies (if any)
go mod download

# Run the application
go run main.go
🎮 Usage Guide
1️⃣ CLI Mode — Get Weather
bash
# Basic usage
go run main.go London

# City names with spaces
go run main.go "New York"

# Country included for better accuracy
go run main.go "Paris, France"
Sample Output:

text
┌─────────────────────────────────────────┐
│ ☁️ London, United Kingdom
│ 🌡️  Temperature: 12°C
│ 💧 Humidity: 76%
│ 🌬️  Wind: 15 km/h
│ ☁️  Conditions: Partly cloudy
└─────────────────────────────────────────┘
2️⃣ JSON Mode — Raw Output
bash
go run main.go Tokyo -json
Sample Output:

json
{"current_condition":[{"temp_C":"18","humidity":"65","weatherDesc":[{"value":"Sunny"}],"windspeedKmph":"10"}],"nearest_area":[{"areaName":[{"value":"Tokyo"}],"country":[{"value":"Japan"}]}]}
3️⃣ Server Mode — HTTP API
bash
# Start the server
go run main.go --server
Output:

text
🚀 Server starting on http://localhost:8080
   Try: curl http://localhost:8080/weather/London
   Health: curl http://localhost:8080/health
Test the server:

bash
# Get weather via HTTP
curl http://localhost:8080/weather/Paris

# Check server health
curl http://localhost:8080/health

# Response: {"status":"ok","service":"go-weather-cli"}
4️⃣ Help — See All Options
bash
go run main.go
Output:

text
Usage:
  go run main.go [city]          - Get weather for city
  go run main.go [city] -json    - Get JSON output
  go run main.go --server        - Start HTTP server on :8080
🧪 Testing
bash
# Run all tests
go test -v

# Run with coverage report
go test -cover

# Run specific test file
go test -v weather_test.go
Expected output:

text
=== RUN   TestParseWeatherJSON
--- PASS: TestParseWeatherJSON (0.00s)
PASS
ok      weathercli      0.123s
📁 Project Structure
text
go-weather-cli/
│
├── main.go              # Main application (CLI + HTTP server)
├── weather_test.go      # Unit tests
├── go.mod               # Go module definition
├── go.sum               # Dependency checksums
├── README.md            # This file
└── toolkit-doc.md       # Full capstone documentation
🤖 Built With AI
This project was created using AI-assisted development as part of the Moringa AI course. Every line of code was guided by prompts to:

Learn Go syntax from scratch

Debug errors without memorizing docs

Build production-ready error handling

Add both CLI and HTTP server modes

📝 See the AI Prompt Journal in the full documentation for all prompts used.

📚 Documentation
For complete documentation including:

Step-by-step setup instructions

AI prompt journal with 17+ prompts

Common issues and fixes

Code walkthrough

➡️ View Full Toolkit Document

📄 License
This project is licensed under the MIT License — feel free to use, modify, and share!

🙏 Acknowledgements
wttr.in for the free weather API

Moringa School AI course

The Go community for excellent documentation

📬 Connect
Have questions or suggestions? Open an issue on GitHub or reach out!

Built with ☕ and 🤖 in 4 days
"Learn a new language faster with AI as your pair programmer
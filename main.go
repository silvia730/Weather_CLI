package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
	"unicode/utf8"
)

// ── ANSI color codes ─────────────────────────────────────────────────
const (
	colorReset  = "\033[0m"
	colorBold   = "\033[1m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorCyan   = "\033[36m"
	colorWhite  = "\033[97m"
)

// ── Limits & timeouts ────────────────────────────────────────────────
const (
	maxCityLength  = 100
	requestTimeout = 10 * time.Second
	retryDelay     = 2 * time.Second
	maxRetries     = 1
)

// ── Sentinel errors ──────────────────────────────────────────────────
var (
	ErrNoInternet  = errors.New("no internet connection")
	ErrAPIDown     = errors.New("weather API is unavailable")
	ErrRateLimit   = errors.New("rate limited by weather API")
	ErrCityEmpty   = errors.New("city name is empty")
	ErrCityTooLong = errors.New("city name is too long")
	ErrCityInvalid = errors.New("city name contains invalid characters")
	ErrCityUnknown = errors.New("city not found")
	ErrBadData     = errors.New("could not parse weather data")
)

// ── HTTP client with timeout ──────────────────────────────────────────
var httpClient = &http.Client{
	Timeout: requestTimeout,
}

// ═════════════════════════════════════════════════════════════════════
// STRUCTS
// ═════════════════════════════════════════════════════════════════════

// Raw wttr.in response
type WeatherResponse struct {
	CurrentCondition []CurrentCondition `json:"current_condition"`
	Weather          []Weather          `json:"weather"`
	NearestArea      []NearestArea      `json:"nearest_area"`
}

type CurrentCondition struct {
	TempC       string        `json:"temp_C"`
	TempF       string        `json:"temp_F"`
	FeelsLikeC  string        `json:"FeelsLikeC"`
	Humidity    string        `json:"humidity"`
	WindSpeedKm string        `json:"windspeedKmph"`
	WindDir     string        `json:"winddir16Point"`
	Visibility  string        `json:"visibility"`
	WeatherDesc []ValueHolder `json:"weatherDesc"`
}

type Weather struct {
	Date      string      `json:"date"`
	MaxTempC  string      `json:"maxtempC"`
	MinTempC  string      `json:"mintempC"`
	SunHour   string      `json:"sunHour"`
	UVIndex   string      `json:"uvIndex"`
	Astronomy []Astronomy `json:"astronomy"`
}

type Astronomy struct {
	Sunrise string `json:"sunrise"`
	Sunset  string `json:"sunset"`
}

type NearestArea struct {
	AreaName []ValueHolder `json:"areaName"`
	Country  []ValueHolder `json:"country"`
}

type ValueHolder struct {
	Value string `json:"value"`
}

// Clean API response (used by HTTP server)
type WeatherAPIResponse struct {
	City        string          `json:"city"`
	Country     string          `json:"country"`
	Temperature TemperatureInfo `json:"temperature"`
	Condition   string          `json:"condition"`
	Humidity    string          `json:"humidity"`
	Wind        WindInfo        `json:"wind"`
	Visibility  string          `json:"visibility_km"`
	Forecast    ForecastInfo    `json:"forecast"`
}

type TemperatureInfo struct {
	CurrentC  string `json:"current_c"`
	CurrentF  string `json:"current_f"`
	FeelsLike string `json:"feels_like_c"`
	HighC     string `json:"high_c"`
	LowC      string `json:"low_c"`
}

type WindInfo struct {
	SpeedKmph string `json:"speed_kmph"`
	Direction string `json:"direction"`
}

type ForecastInfo struct {
	Date     string `json:"date"`
	Sunrise  string `json:"sunrise"`
	Sunset   string `json:"sunset"`
	SunHours string `json:"sun_hours"`
	UVIndex  string `json:"uv_index"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	City    string `json:"city,omitempty"`
}

// ═════════════════════════════════════════════════════════════════════
// INPUT VALIDATION
// ═════════════════════════════════════════════════════════════════════

func validateCity(city string) error {
	if strings.TrimSpace(city) == "" {
		return ErrCityEmpty
	}

	if utf8.RuneCountInString(city) > maxCityLength {
		return fmt.Errorf("%w: max %d characters, got %d",
			ErrCityTooLong, maxCityLength, utf8.RuneCountInString(city))
	}

	trimmed  := strings.TrimSpace(city)
	allDigits := true
	for _, r := range trimmed {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			r == ' ' || r == '-' || r == '\'' || r == '.' {
			allDigits = false
			continue
		}
		if r < '0' || r > '9' {
			return fmt.Errorf("%w: unexpected character %q",
				ErrCityInvalid, string(r))
		}
	}
	if allDigits {
		return fmt.Errorf("%w: city name cannot be only numbers", ErrCityInvalid)
	}

	return nil
}

// ═════════════════════════════════════════════════════════════════════
// WEATHER FETCHING
// ═════════════════════════════════════════════════════════════════════

// doRequest performs a single HTTP call to wttr.in — no retry logic here.
func doRequest(encodedCity string) (*WeatherResponse, error) {
	endpoint := fmt.Sprintf("https://wttr.in/%s?format=j1", encodedCity)

	resp, err := httpClient.Get(endpoint)
	if err != nil {
		errStr := err.Error()
		switch {
		case strings.Contains(errStr, "no such host"),
			strings.Contains(errStr, "network is unreachable"),
			strings.Contains(errStr, "connection refused"):
			return nil, fmt.Errorf("%w: %s", ErrNoInternet, err)

		case strings.Contains(errStr, "context deadline exceeded"),
			strings.Contains(errStr, "timeout"):
			return nil, fmt.Errorf("%w: timed out after %s",
				ErrAPIDown, requestTimeout)

		default:
			return nil, fmt.Errorf("%w: %s", ErrAPIDown, err)
		}
	}
	defer resp.Body.Close()

	// 429 — caller will wait and retry
	if resp.StatusCode == http.StatusTooManyRequests {
		return nil, ErrRateLimit
	}

	// 5xx / gateway errors
	if resp.StatusCode == http.StatusInternalServerError ||
		resp.StatusCode == http.StatusBadGateway ||
		resp.StatusCode == http.StatusServiceUnavailable {
		return nil, fmt.Errorf("%w: server returned HTTP %d",
			ErrAPIDown, resp.StatusCode)
	}

	// Read body — cap at 1 MB
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("%w: failed to read response body", ErrAPIDown)
	}

	// wttr.in returns plain text for unknown cities instead of JSON
	bodyStr := string(body)
	if strings.Contains(bodyStr, "Unknown location") ||
		strings.Contains(bodyStr, "ERROR") ||
		!strings.HasPrefix(strings.TrimSpace(bodyStr), "{") {
		return nil, fmt.Errorf("%w", ErrCityUnknown)
	}

	var weather WeatherResponse
	if err := json.Unmarshal(body, &weather); err != nil {
		return nil, fmt.Errorf("%w: %s", ErrBadData, err)
	}

	if len(weather.CurrentCondition) == 0 || len(weather.Weather) == 0 {
		return nil, fmt.Errorf("%w: empty payload", ErrCityUnknown)
	}

	return &weather, nil
}

// fetchWeather validates, encodes, calls doRequest and retries once on 429.
func fetchWeather(city string) (*WeatherResponse, error) {
	if err := validateCity(city); err != nil {
		return nil, err
	}

	encodedCity := url.QueryEscape(strings.TrimSpace(city))

	// First attempt
	result, err := doRequest(encodedCity)
	if err == nil {
		return result, nil
	}

	// Only retry on rate limit
	if !errors.Is(err, ErrRateLimit) {
		return nil, err
	}

	// Wait then retry once
	fmt.Fprintf(os.Stderr,
		"\n  ⏳  Rate limited — waiting %s before retry...\n\n", retryDelay)
	time.Sleep(retryDelay)

	result, err = doRequest(encodedCity)
	if err == nil {
		return result, nil
	}

	if errors.Is(err, ErrRateLimit) {
		return nil, fmt.Errorf("%w: still rate limited after retry — try again later",
			ErrRateLimit)
	}

	return nil, err
}

// ═════════════════════════════════════════════════════════════════════
// BUILD CLEAN API RESPONSE
// ═════════════════════════════════════════════════════════════════════

func buildAPIResponse(city string, w *WeatherResponse) WeatherAPIResponse {
	current     := w.CurrentCondition[0]
	today       := w.Weather[0]
	cityName    := city
	countryName := ""

	if len(w.NearestArea) > 0 {
		a := w.NearestArea[0]
		if len(a.AreaName) > 0 {
			cityName = a.AreaName[0].Value
		}
		if len(a.Country) > 0 {
			countryName = a.Country[0].Value
		}
	}

	sunrise, sunset := "", ""
	if len(today.Astronomy) > 0 {
		sunrise = today.Astronomy[0].Sunrise
		sunset  = today.Astronomy[0].Sunset
	}

	return WeatherAPIResponse{
		City:    cityName,
		Country: countryName,
		Temperature: TemperatureInfo{
			CurrentC:  current.TempC,
			CurrentF:  current.TempF,
			FeelsLike: current.FeelsLikeC,
			HighC:     today.MaxTempC,
			LowC:      today.MinTempC,
		},
		Condition: strings.TrimSpace(current.WeatherDesc[0].Value),
		Humidity:  current.Humidity,
		Wind: WindInfo{
			SpeedKmph: current.WindSpeedKm,
			Direction: current.WindDir,
		},
		Visibility: current.Visibility,
		Forecast: ForecastInfo{
			Date:     today.Date,
			Sunrise:  sunrise,
			Sunset:   sunset,
			SunHours: today.SunHour,
			UVIndex:  today.UVIndex,
		},
	}
}

// ═════════════════════════════════════════════════════════════════════
// ERROR CLASSIFICATION
// ═════════════════════════════════════════════════════════════════════

type friendlyError struct {
	headline string
	tip      string
	code     int
}

func classify(err error) friendlyError {
	switch {
	case errors.Is(err, ErrCityEmpty):
		return friendlyError{
			headline: "No city name provided.",
			tip:      "Usage: go run main.go <city>   e.g. go run main.go Nairobi",
			code:     1,
		}
	case errors.Is(err, ErrCityTooLong):
		return friendlyError{
			headline: fmt.Sprintf("City name is too long (max %d chars).", maxCityLength),
			tip:      "Try a shorter or more specific name.",
			code:     1,
		}
	case errors.Is(err, ErrCityInvalid):
		return friendlyError{
			headline: "City name contains invalid characters.",
			tip:      `Use letters, spaces, hyphens or apostrophes. e.g. "New York"`,
			code:     1,
		}
	case errors.Is(err, ErrCityUnknown):
		return friendlyError{
			headline: "City not found.",
			tip:      "Check the spelling or try a nearby major city.",
			code:     2,
		}
	case errors.Is(err, ErrNoInternet):
		return friendlyError{
			headline: "No internet connection.",
			tip:      "Check your network and try again.",
			code:     3,
		}
	case errors.Is(err, ErrRateLimit):
		return friendlyError{
			headline: "Too many requests — API rate limited us.",
			tip:      "Wait a moment and try again.",
			code:     5,
		}
	case errors.Is(err, ErrAPIDown):
		return friendlyError{
			headline: "Weather service is unavailable.",
			tip:      "The service may be down. Try again in a few minutes.",
			code:     4,
		}
	case errors.Is(err, ErrBadData):
		return friendlyError{
			headline: "Received unexpected data from the weather service.",
			tip:      "This is likely temporary. Try again shortly.",
			code:     4,
		}
	default:
		return friendlyError{
			headline: "An unexpected error occurred.",
			tip:      err.Error(),
			code:     1,
		}
	}
}

// ═════════════════════════════════════════════════════════════════════
// CLI HELPERS
// ═════════════════════════════════════════════════════════════════════

func colorize(color, text string) string { return color + text + colorReset }
func bold(text string) string            { return colorBold + text + colorReset }

func weatherEmoji(condition string) string {
	c := strings.ToLower(condition)
	switch {
	case strings.Contains(c, "sunny") || strings.Contains(c, "clear"):
		return "☀️ "
	case strings.Contains(c, "partly"):
		return "⛅ "
	case strings.Contains(c, "overcast") || strings.Contains(c, "cloudy"):
		return "☁️ "
	case strings.Contains(c, "rain") || strings.Contains(c, "drizzle") ||
		strings.Contains(c, "shower"):
		return "🌧️ "
	case strings.Contains(c, "snow") || strings.Contains(c, "blizzard"):
		return "❄️ "
	case strings.Contains(c, "thunder") || strings.Contains(c, "storm"):
		return "⛈️ "
	case strings.Contains(c, "fog") || strings.Contains(c, "mist"):
		return "🌫️ "
	default:
		return "🌡️ "
	}
}

func tempColor(tempStr string) string {
	var temp int
	fmt.Sscanf(tempStr, "%d", &temp)
	switch {
	case temp <= 0:
		return colorCyan
	case temp <= 10:
		return colorBlue
	case temp <= 20:
		return colorGreen
	case temp <= 30:
		return colorYellow
	default:
		return colorRed
	}
}

func uvLabel(uvStr string) string {
	var uv int
	fmt.Sscanf(uvStr, "%d", &uv)
	switch {
	case uv <= 2:
		return colorize(colorGreen, fmt.Sprintf("%d (Low)", uv))
	case uv <= 5:
		return colorize(colorYellow, fmt.Sprintf("%d (Moderate)", uv))
	case uv <= 7:
		return colorize(colorYellow, fmt.Sprintf("%d (High)", uv))
	default:
		return colorize(colorRed, fmt.Sprintf("%d (Very High)", uv))
	}
}

func printBorder(width int, char string) {
	fmt.Println(colorize(colorCyan, strings.Repeat(char, width)))
}

func printRow(label, value string) {
	fmt.Printf("  %s%-16s%s %s\n",
		colorize(colorCyan, "│ "), bold(label), ":", value)
}

func printError(headline, tip string) {
	fmt.Fprintln(os.Stderr)
	fmt.Fprintln(os.Stderr, colorize(colorRed, "  ╔══════════════════════════════════════════╗"))
	fmt.Fprintln(os.Stderr, colorize(colorRed, "  ║  ⚠️  Error                               ║"))
	fmt.Fprintln(os.Stderr, colorize(colorRed, "  ╠══════════════════════════════════════════╣"))
	fmt.Fprintf(os.Stderr,  colorize(colorRed,  "  ║  %-41s║\n"), headline)
	fmt.Fprintln(os.Stderr, colorize(colorRed, "  ╚══════════════════════════════════════════╝"))
	if tip != "" {
		fmt.Fprintln(os.Stderr)
		fmt.Fprintln(os.Stderr, colorize(colorYellow, "  💡 "+tip))
	}
	fmt.Fprintln(os.Stderr)
}

func exitWithError(err error) {
	fe := classify(err)
	printError(fe.headline, fe.tip)
	os.Exit(fe.code)
}

// ═════════════════════════════════════════════════════════════════════
// CLI MODE
// ═════════════════════════════════════════════════════════════════════

func runCLI(city string) {
	fmt.Printf("\n  %s Looking up weather for %s...\n\n",
		colorize(colorCyan, "🔍"), bold(city))

	w, err := fetchWeather(city)
	if err != nil {
		exitWithError(err)
	}

	api      := buildAPIResponse(city, w)
	tc       := tempColor(api.Temperature.CurrentC)
	emoji    := weatherEmoji(api.Condition)
	width    := 44
	fullCity := api.City
	if api.Country != "" {
		fullCity = fmt.Sprintf("%s, %s", api.City, api.Country)
	}

	fmt.Println()
	printBorder(width, "═")
	fmt.Println(bold(colorize(colorWhite,
		fmt.Sprintf("  🌍  Weather · %s", fullCity))))
	printBorder(width, "═")
	fmt.Println()

	fmt.Println(bold(colorize(colorYellow, "  ▸ Current Conditions")))
	fmt.Println()
	printRow("Condition",
		fmt.Sprintf("%s %s", emoji, colorize(colorWhite, api.Condition)))
	printRow("Temperature",
		fmt.Sprintf("%s  %s°C / %s°F", emoji,
			colorize(tc, api.Temperature.CurrentC), api.Temperature.CurrentF))
	printRow("Feels Like",
		fmt.Sprintf("🌡️  %s°C", colorize(tc, api.Temperature.FeelsLike)))
	printRow("Humidity",
		fmt.Sprintf("💧 %s%%", colorize(colorBlue, api.Humidity)))
	printRow("Wind",
		fmt.Sprintf("💨 %s km/h %s",
			colorize(colorCyan, api.Wind.SpeedKmph), api.Wind.Direction))
	printRow("Visibility",
		fmt.Sprintf("👁️  %s km", colorize(colorGreen, api.Visibility)))

	fmt.Println()
	printBorder(width, "─")
	fmt.Println()

	fmt.Println(bold(colorize(colorYellow, "  ▸ Today's Forecast")))
	fmt.Println()
	printRow("Date",
		fmt.Sprintf("📅  %s", api.Forecast.Date))
	printRow("High / Low",
		fmt.Sprintf("🔺 %s°C  🔻 %s°C",
			colorize(colorRed, api.Temperature.HighC),
			colorize(colorBlue, api.Temperature.LowC)))
	printRow("Sunrise",
		fmt.Sprintf("🌅  %s", api.Forecast.Sunrise))
	printRow("Sunset",
		fmt.Sprintf("🌇  %s", api.Forecast.Sunset))
	printRow("Sun Hours",
		fmt.Sprintf("☀️  %s hrs", colorize(colorYellow, api.Forecast.SunHours)))
	printRow("UV Index",
		fmt.Sprintf("🔆  %s", uvLabel(api.Forecast.UVIndex)))

	fmt.Println()
	printBorder(width, "═")
	fmt.Printf("  %s\n\n",
		colorize(colorCyan, "Powered by wttr.in • Stay safe out there! 🌤️"))
}

// ═════════════════════════════════════════════════════════════════════
// HTTP SERVER MODE
// ═════════════════════════════════════════════════════════════════════

func runServer() {
	// GET /weather/{city}
	http.HandleFunc("/weather/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{
				Error:   "method_not_allowed",
				Message: "Only GET requests are supported",
			})
			return
		}

		city := strings.TrimPrefix(r.URL.Path, "/weather/")
		if decoded, err := url.QueryUnescape(city); err == nil {
			city = decoded
		}
		city = strings.TrimSpace(city)

		if city == "" {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{
				Error:   "missing_city",
				Message: "Provide a city name: /weather/{city}",
			})
			return
		}

		weather, err := fetchWeather(city)
		if err != nil {
			fe := classify(err)
			statusCode := map[int]int{
				1: http.StatusBadRequest,
				2: http.StatusNotFound,
				3: http.StatusBadGateway,
				4: http.StatusServiceUnavailable,
				5: http.StatusTooManyRequests,
			}[fe.code]
			if statusCode == 0 {
				statusCode = http.StatusInternalServerError
			}
			writeJSON(w, statusCode, ErrorResponse{
				Error:   err.Error(),
				Message: fe.headline + " " + fe.tip,
				City:    city,
			})
			fmt.Fprintf(os.Stderr, "  ❌  [%s] GET /weather/%s → %d\n",
				r.RemoteAddr, city, statusCode)
			return
		}

		api := buildAPIResponse(city, weather)
		writeJSON(w, http.StatusOK, api)
		fmt.Printf("  ✅  [%s] GET /weather/%s → 200 OK\n",
			r.RemoteAddr, city)
	})

	// GET /health
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{
				Error:   "method_not_allowed",
				Message: "Only GET requests are supported",
			})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{
			"status":  "ok",
			"service": "go-weather-cli",
			"version": "1.0.0",
		})
		fmt.Printf("  💚  [%s] GET /health → 200 OK\n", r.RemoteAddr)
	})

	// GET / — usage info
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"service":   "go-weather-cli",
			"version":   "1.0.0",
			"endpoints": []string{
				"GET /weather/{city}",
				"GET /health",
				"GET /",
			},
			"example": "GET /weather/Nairobi",
		})
	})

	port := ":8080"
	fmt.Println()
	printBorder(44, "═")
	fmt.Println(bold(colorize(colorWhite, "  🌐  Weather API Server")))
	printBorder(44, "═")
	fmt.Println()
	fmt.Printf("  %s Server running at %s\n",
		colorize(colorGreen, "▸"),
		bold(colorize(colorCyan, "http://localhost"+port)))
	fmt.Println()
	fmt.Println(colorize(colorYellow, "  Endpoints:"))
	fmt.Printf("  %s GET /weather/{city}\n", colorize(colorCyan, "│"))
	fmt.Printf("  %s GET /health\n",         colorize(colorCyan, "│"))
	fmt.Printf("  %s GET /\n",               colorize(colorCyan, "│"))
	fmt.Println()
	fmt.Println(colorize(colorYellow, "  Try it:"))
	fmt.Printf("  %s curl http://localhost%s/weather/Nairobi\n",
		colorize(colorCyan, "│"), port)
	fmt.Printf("  %s curl \"http://localhost%s/weather/New%%20York\"\n",
		colorize(colorCyan, "│"), port)
	fmt.Printf("  %s curl http://localhost%s/health\n",
		colorize(colorCyan, "│"), port)
	fmt.Println()
	printBorder(44, "─")
	fmt.Println(colorize(colorCyan, "  Press Ctrl+C to stop the server"))
	printBorder(44, "═")
	fmt.Println()

	if err := http.ListenAndServe(port, nil); err != nil {
		printError("Server failed to start.", err.Error())
		os.Exit(1)
	}
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.Encode(data)
}

// ═════════════════════════════════════════════════════════════════════
// ENTRY POINT
// ═════════════════════════════════════════════════════════════════════

func main() {
	if len(os.Args) < 2 {
		printError(
			"No arguments provided.",
			"CLI: go run main.go <city>  |  Server: go run main.go --server",
		)
		os.Exit(1)
	}

	switch os.Args[1] {
	case "--server":
		runServer()
	default:
		runCLI(os.Args[1])
	}
}
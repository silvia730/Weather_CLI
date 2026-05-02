package main

import (
	"encoding/json"
	"errors"
	"testing"
)

// ═════════════════════════════════════════════════════════════════════
// FAKE JSON FIXTURES — no network needed
// ═════════════════════════════════════════════════════════════════════

const validWeatherJSON = `{
	"current_condition": [{
		"temp_C": "22",
		"temp_F": "71",
		"FeelsLikeC": "20",
		"humidity": "65",
		"windspeedKmph": "14",
		"winddir16Point": "NE",
		"visibility": "10",
		"weatherDesc": [{"value": "Partly cloudy"}]
	}],
	"weather": [{
		"date": "2026-05-01",
		"maxtempC": "26",
		"mintempC": "14",
		"sunHour": "9.5",
		"uvIndex": "5",
		"astronomy": [{
			"sunrise": "06:21 AM",
			"sunset":  "06:33 PM"
		}]
	}],
	"nearest_area": [{
		"areaName": [{"value": "Nairobi"}],
		"country":  [{"value": "Kenya"}]
	}]
}`

// Missing current_condition entirely
const missingCurrentConditionJSON = `{
	"current_condition": [],
	"weather": [{
		"date": "2026-05-01",
		"maxtempC": "26",
		"mintempC": "14",
		"sunHour": "9.5",
		"uvIndex": "5",
		"astronomy": [{"sunrise": "06:21 AM", "sunset": "06:33 PM"}]
	}],
	"nearest_area": [{"areaName": [{"value": "Nairobi"}], "country": [{"value": "Kenya"}]}]
}`

// Missing weather forecast block
const missingWeatherJSON = `{
	"current_condition": [{
		"temp_C": "22",
		"temp_F": "71",
		"FeelsLikeC": "20",
		"humidity": "65",
		"windspeedKmph": "14",
		"winddir16Point": "NE",
		"visibility": "10",
		"weatherDesc": [{"value": "Sunny"}]
	}],
	"weather": [],
	"nearest_area": [{"areaName": [{"value": "Nairobi"}], "country": [{"value": "Kenya"}]}]
}`

// Completely broken JSON
const invalidJSON = `{ this is not valid json }`

// wttr.in plain-text response for unknown city
const unknownCityResponse = `Unknown location; please try different location.`

// Empty object — parses but has no useful data
const emptyObjectJSON = `{}`

// ═════════════════════════════════════════════════════════════════════
// HELPER — parse JSON the same way fetchWeather does, without network
// ═════════════════════════════════════════════════════════════════════

func parseWeatherJSON(body string) (*WeatherResponse, error) {
	var w WeatherResponse
	if err := json.Unmarshal([]byte(body), &w); err != nil {
		return nil, errors.New("could not parse weather data: " + err.Error())
	}
	if len(w.CurrentCondition) == 0 || len(w.Weather) == 0 {
		return nil, ErrCityUnknown
	}
	return &w, nil
}

// ═════════════════════════════════════════════════════════════════════
// TESTS — parsing
// ═════════════════════════════════════════════════════════════════════

func TestParseValidWeatherJSON(t *testing.T) {
	w, err := parseWeatherJSON(validWeatherJSON)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if w == nil {
		t.Fatal("expected WeatherResponse, got nil")
	}
}

func TestParseCurrentCondition(t *testing.T) {
	w, err := parseWeatherJSON(validWeatherJSON)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	cc := w.CurrentCondition[0]

	tests := []struct {
		field string
		got   string
		want  string
	}{
		{"TempC",       cc.TempC,       "22"},
		{"TempF",       cc.TempF,       "71"},
		{"FeelsLikeC",  cc.FeelsLikeC,  "20"},
		{"Humidity",    cc.Humidity,    "65"},
		{"WindSpeedKm", cc.WindSpeedKm, "14"},
		{"WindDir",     cc.WindDir,     "NE"},
		{"Visibility",  cc.Visibility,  "10"},
	}

	for _, tt := range tests {
		t.Run(tt.field, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("%s: got %q, want %q", tt.field, tt.got, tt.want)
			}
		})
	}
}

func TestParseWeatherDescription(t *testing.T) {
	w, err := parseWeatherJSON(validWeatherJSON)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	cc := w.CurrentCondition[0]
	if len(cc.WeatherDesc) == 0 {
		t.Fatal("expected at least one WeatherDesc entry")
	}

	got  := cc.WeatherDesc[0].Value
	want := "Partly cloudy"
	if got != want {
		t.Errorf("WeatherDesc: got %q, want %q", got, want)
	}
}

func TestParseForecast(t *testing.T) {
	w, err := parseWeatherJSON(validWeatherJSON)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	today := w.Weather[0]

	tests := []struct {
		field string
		got   string
		want  string
	}{
		{"Date",     today.Date,     "2026-05-01"},
		{"MaxTempC", today.MaxTempC, "26"},
		{"MinTempC", today.MinTempC, "14"},
		{"SunHour",  today.SunHour,  "9.5"},
		{"UVIndex",  today.UVIndex,  "5"},
	}

	for _, tt := range tests {
		t.Run(tt.field, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("%s: got %q, want %q", tt.field, tt.got, tt.want)
			}
		})
	}
}

func TestParseAstronomy(t *testing.T) {
	w, err := parseWeatherJSON(validWeatherJSON)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	today := w.Weather[0]
	if len(today.Astronomy) == 0 {
		t.Fatal("expected astronomy data")
	}

	ast := today.Astronomy[0]
	if ast.Sunrise != "06:21 AM" {
		t.Errorf("Sunrise: got %q, want %q", ast.Sunrise, "06:21 AM")
	}
	if ast.Sunset != "06:33 PM" {
		t.Errorf("Sunset: got %q, want %q", ast.Sunset, "06:33 PM")
	}
}

func TestParseNearestArea(t *testing.T) {
	w, err := parseWeatherJSON(validWeatherJSON)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	if len(w.NearestArea) == 0 {
		t.Fatal("expected nearest_area data")
	}

	area := w.NearestArea[0]

	if len(area.AreaName) == 0 || area.AreaName[0].Value != "Nairobi" {
		t.Errorf("AreaName: got %v, want Nairobi", area.AreaName)
	}
	if len(area.Country) == 0 || area.Country[0].Value != "Kenya" {
		t.Errorf("Country: got %v, want Kenya", area.Country)
	}
}

// ═════════════════════════════════════════════════════════════════════
// TESTS — error cases
// ═════════════════════════════════════════════════════════════════════

func TestParseInvalidJSON(t *testing.T) {
	_, err := parseWeatherJSON(invalidJSON)
	if err == nil {
		t.Fatal("expected error for invalid JSON, got nil")
	}
}

func TestParseMissingCurrentCondition(t *testing.T) {
	_, err := parseWeatherJSON(missingCurrentConditionJSON)
	if err == nil {
		t.Fatal("expected error for missing current_condition, got nil")
	}
	if !errors.Is(err, ErrCityUnknown) {
		t.Errorf("expected ErrCityUnknown, got: %v", err)
	}
}

func TestParseMissingWeather(t *testing.T) {
	_, err := parseWeatherJSON(missingWeatherJSON)
	if err == nil {
		t.Fatal("expected error for missing weather block, got nil")
	}
	if !errors.Is(err, ErrCityUnknown) {
		t.Errorf("expected ErrCityUnknown, got: %v", err)
	}
}

func TestParseEmptyObject(t *testing.T) {
	_, err := parseWeatherJSON(emptyObjectJSON)
	if err == nil {
		t.Fatal("expected error for empty object, got nil")
	}
}

func TestUnknownCityPlainText(t *testing.T) {
	// wttr.in returns plain text (not JSON) for bad city names
	_, err := parseWeatherJSON(unknownCityResponse)
	if err == nil {
		t.Fatal("expected error for plain-text unknown city response, got nil")
	}
}

// ═════════════════════════════════════════════════════════════════════
// TESTS — buildAPIResponse
// ═════════════════════════════════════════════════════════════════════

func TestBuildAPIResponse(t *testing.T) {
	w, err := parseWeatherJSON(validWeatherJSON)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	api := buildAPIResponse("Nairobi", w)

	if api.City != "Nairobi" {
		t.Errorf("City: got %q, want %q", api.City, "Nairobi")
	}
	if api.Country != "Kenya" {
		t.Errorf("Country: got %q, want %q", api.Country, "Kenya")
	}
	if api.Condition != "Partly cloudy" {
		t.Errorf("Condition: got %q, want %q", api.Condition, "Partly cloudy")
	}
	if api.Temperature.CurrentC != "22" {
		t.Errorf("Temperature.CurrentC: got %q, want %q", api.Temperature.CurrentC, "22")
	}
	if api.Temperature.HighC != "26" {
		t.Errorf("Temperature.HighC: got %q, want %q", api.Temperature.HighC, "26")
	}
	if api.Temperature.LowC != "14" {
		t.Errorf("Temperature.LowC: got %q, want %q", api.Temperature.LowC, "14")
	}
	if api.Wind.SpeedKmph != "14" {
		t.Errorf("Wind.SpeedKmph: got %q, want %q", api.Wind.SpeedKmph, "14")
	}
	if api.Wind.Direction != "NE" {
		t.Errorf("Wind.Direction: got %q, want %q", api.Wind.Direction, "NE")
	}
	if api.Forecast.Sunrise != "06:21 AM" {
		t.Errorf("Forecast.Sunrise: got %q, want %q", api.Forecast.Sunrise, "06:21 AM")
	}
	if api.Forecast.UVIndex != "5" {
		t.Errorf("Forecast.UVIndex: got %q, want %q", api.Forecast.UVIndex, "5")
	}
}

// ═════════════════════════════════════════════════════════════════════
// TESTS — validateCity
// ═════════════════════════════════════════════════════════════════════

func TestValidateCityValid(t *testing.T) {
	valid := []string{
		"Nairobi",
		"New York",
		"N'Djamena",
		"Sao Paulo",
		"Mexico City",
		"Los Angeles",
	}
	for _, city := range valid {
		t.Run(city, func(t *testing.T) {
			if err := validateCity(city); err != nil {
				t.Errorf("expected valid city %q to pass, got: %v", city, err)
			}
		})
	}
}

func TestValidateCityEmpty(t *testing.T) {
	cases := []string{"", "   ", "\t"}
	for _, c := range cases {
		t.Run("empty:"+c, func(t *testing.T) {
			err := validateCity(c)
			if err == nil {
				t.Error("expected ErrCityEmpty, got nil")
			}
			if !errors.Is(err, ErrCityEmpty) {
				t.Errorf("expected ErrCityEmpty, got: %v", err)
			}
		})
	}
}

func TestValidateCityTooLong(t *testing.T) {
	long := ""
	for i := 0; i < 101; i++ {
		long += "a"
	}
	err := validateCity(long)
	if err == nil {
		t.Fatal("expected ErrCityTooLong, got nil")
	}
	if !errors.Is(err, ErrCityTooLong) {
		t.Errorf("expected ErrCityTooLong, got: %v", err)
	}
}

func TestValidateCityInvalidChars(t *testing.T) {
	invalid := []string{
		"City@Domain",
		"Tokyo#1",
		"Paris!",
		"Rome&Milan",
		"Berlin/Munich",
	}
	for _, city := range invalid {
		t.Run(city, func(t *testing.T) {
			err := validateCity(city)
			if err == nil {
				t.Errorf("expected ErrCityInvalid for %q, got nil", city)
			}
			if !errors.Is(err, ErrCityInvalid) {
				t.Errorf("expected ErrCityInvalid for %q, got: %v", city, err)
			}
		})
	}
}

func TestValidateCityDigitsOnly(t *testing.T) {
	err := validateCity("12345")
	if err == nil {
		t.Fatal("expected ErrCityInvalid for digits-only input, got nil")
	}
	if !errors.Is(err, ErrCityInvalid) {
		t.Errorf("expected ErrCityInvalid, got: %v", err)
	}
}

// ═════════════════════════════════════════════════════════════════════
// TESTS — weatherEmoji
// ═════════════════════════════════════════════════════════════════════

func TestWeatherEmoji(t *testing.T) {
	tests := []struct {
		condition string
		want      string
	}{
		{"Sunny",          "☀️ "},
		{"Clear",          "☀️ "},
		{"Partly cloudy",  "⛅ "},
		{"Overcast",       "☁️ "},
		{"Cloudy",         "☁️ "},
		{"Light rain",     "🌧️ "},
		{"Drizzle",        "🌧️ "},
		{"Rain shower",    "🌧️ "},
		{"Snow",           "❄️ "},
		{"Blizzard",       "❄️ "},
		{"Thunderstorm",   "⛈️ "},
		{"Fog",            "🌫️ "},
		{"Mist",           "🌫️ "},
		{"Windy day",      "🌡️ "}, // fallback
	}

	for _, tt := range tests {
		t.Run(tt.condition, func(t *testing.T) {
			got := weatherEmoji(tt.condition)
			if got != tt.want {
				t.Errorf("weatherEmoji(%q): got %q, want %q",
					tt.condition, got, tt.want)
			}
		})
	}
}

// ═════════════════════════════════════════════════════════════════════
// TESTS — classify (error → exit code)
// ═════════════════════════════════════════════════════════════════════

func TestClassifyErrorCodes(t *testing.T) {
	tests := []struct {
		err      error
		wantCode int
	}{
		{ErrCityEmpty,   1},
		{ErrCityTooLong, 1},
		{ErrCityInvalid, 1},
		{ErrCityUnknown, 2},
		{ErrNoInternet,  3},
		{ErrAPIDown,     4},
		{ErrBadData,     4},
		{ErrRateLimit,   5},
	}

	for _, tt := range tests {
		t.Run(tt.err.Error(), func(t *testing.T) {
			fe := classify(tt.err)
			if fe.code != tt.wantCode {
				t.Errorf("classify(%v): got code %d, want %d",
					tt.err, fe.code, tt.wantCode)
			}
			if fe.headline == "" {
				t.Errorf("classify(%v): headline should not be empty", tt.err)
			}
			if fe.tip == "" {
				t.Errorf("classify(%v): tip should not be empty", tt.err)
			}
		})
	}
}
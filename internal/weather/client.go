package weather

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"time"
)

var (
	ErrCityNotFound   = errors.New("city not found")
	ErrAPIUnavailable = errors.New("api unavailable")
)

type Client struct {
	apiKey     string
	httpClient *http.Client
}

func NewClient(apiKey string) *Client {
	return &Client{
		apiKey: apiKey,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 100,
				IdleConnTimeout:     90 * time.Second,
			},
		},
	}
}

func (c *Client) Fetch(city, lang string) (*WeatherData, error) {
	if lang == "" {
		lang = "ru"
	}

	params := url.Values{
		"q":     {city},
		"appid": {c.apiKey},
		"lang":  {lang},
		"units": {"metric"},
	}

	resp, err := c.httpClient.Get("https://api.openweathermap.org/data/2.5/weather?" + params.Encode())
	if err != nil {
		slog.Error("API request failed", "error", err)
		return nil, ErrAPIUnavailable
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		return nil, ErrCityNotFound
	}
	if resp.StatusCode != 200 {
		slog.Error("API error", "status", resp.StatusCode, "city", city)
		return nil, ErrAPIUnavailable
	}

	var data OpenWeatherResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, ErrAPIUnavailable
	}

	description := ""
	if len(data.Weather) > 0 {
		description = data.Weather[0].Description
	}

	return &WeatherData{
		City:        data.Name,
		Temp:        int(data.Main.Temp),
		Description: description,
		Wind:        data.Wind.Speed,
		Humidity:    data.Main.Humidity,
		Icon:        getWeatherIcon(data.Weather),
		Timezone:    data.Timezone,
		Lang:        lang,
	}, nil
}

func getWeatherIcon(weather []struct {
	Main        string `json:"main"`
	Description string `json:"description"`
}) string {
	if len(weather) == 0 {
		return "🌡"
	}

	icons := map[string]string{
		"Clear":        "☀️",
		"Clouds":       "☁️",
		"Rain":         "🌧",
		"Drizzle":      "🌦",
		"Thunderstorm": "⛈",
		"Snow":         "❄️",
		"Mist":         "🌫",
		"Fog":          "🌫",
		"Haze":         "🌫",
	}

	if icon, ok := icons[weather[0].Main]; ok {
		return icon
	}
	return "🌡"
}

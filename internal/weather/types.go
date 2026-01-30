package weather

// WeatherData - данные о погоде
type WeatherData struct {
	City        string
	Temp        int
	Description string
	Wind        float64
	Humidity    int
	Icon        string
	Timezone    int
	Lang        string
}

// OpenWeatherResponse - ответ от OpenWeatherMap API
type OpenWeatherResponse struct {
	Name     string `json:"name"`
	Timezone int    `json:"timezone"`
	Main     struct {
		Temp     float64 `json:"temp"`
		Humidity int     `json:"humidity"`
	} `json:"main"`
	Weather []struct {
		Main        string `json:"main"`
		Description string `json:"description"`
	} `json:"weather"`
	Wind struct {
		Speed float64 `json:"speed"`
	} `json:"wind"`
}

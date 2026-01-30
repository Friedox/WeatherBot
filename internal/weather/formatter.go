package weather

import (
	"fmt"
	"time"
)

type texts struct {
	weatherIn   string
	temperature string
	wind        string
	humidity    string
	windUnit    string
}

var langTexts = map[string]texts{
	"ru":    {"Погода", "Температура", "Ветер", "Влажность", "м/с"},
	"en":    {"Weather in", "Temperature", "Wind", "Humidity", "m/s"},
	"de":    {"Wetter in", "Temperatur", "Wind", "Luftfeuchtigkeit", "m/s"},
	"fr":    {"Météo à", "Température", "Vent", "Humidité", "m/s"},
	"es":    {"Clima en", "Temperatura", "Viento", "Humedad", "m/s"},
	"zh_cn": {"天气", "温度", "风速", "湿度", "米/秒"},
}

func getTexts(lang string) texts {
	if t, ok := langTexts[lang]; ok {
		return t
	}
	return langTexts["en"]
}

func FormatMessage(w *WeatherData) string {
	loc := time.FixedZone("", w.Timezone)
	now := time.Now().In(loc)
	t := getTexts(w.Lang)

	return fmt.Sprintf(
		"%s %s %s\n\n🌡 %s: %+d°C\n☁️ %s\n💨 %s: %.1f %s\n💧 %s: %d%%\n\n📅 %s, %s",
		w.Icon, t.weatherIn, w.City,
		t.temperature, w.Temp,
		capitalize(w.Description),
		t.wind, w.Wind, t.windUnit,
		t.humidity, w.Humidity,
		now.Format("02.01.2006"), now.Format("15:04"),
	)
}

func FormatMessageWithAlias(w *WeatherData, alias string) string {
	loc := time.FixedZone("", w.Timezone)
	now := time.Now().In(loc)
	t := getTexts(w.Lang)

	return fmt.Sprintf(
		"%s %s %s (%s)\n\n🌡 %s: %+d°C\n☁️ %s\n💨 %s: %.1f %s\n💧 %s: %d%%\n\n📅 %s, %s",
		w.Icon, t.weatherIn, w.City, alias,
		t.temperature, w.Temp,
		capitalize(w.Description),
		t.wind, w.Wind, t.windUnit,
		t.humidity, w.Humidity,
		now.Format("02.01.2006"), now.Format("15:04"),
	)
}

func FormatTitle(w *WeatherData) string {
	return fmt.Sprintf("%s %s: %+d°C, %s", w.Icon, w.City, w.Temp, capitalize(w.Description))
}

func FormatDescription(w *WeatherData) string {
	t := getTexts(w.Lang)
	return fmt.Sprintf("💨 %s: %.1f %s, 💧 %s: %d%%", t.wind, w.Wind, t.windUnit, t.humidity, w.Humidity)
}

func capitalize(s string) string {
	if len(s) == 0 {
		return s
	}
	runes := []rune(s)
	if runes[0] >= 'a' && runes[0] <= 'z' {
		runes[0] -= 32
	} else if runes[0] >= 'а' && runes[0] <= 'я' {
		runes[0] -= 32
	}
	return string(runes)
}

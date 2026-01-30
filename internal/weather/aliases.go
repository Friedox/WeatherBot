package weather

import "strings"

var cityAliases = map[string]string{
	// Россия
	"мск":    "Москва",
	"питер":  "Санкт-Петербург",
	"спб":    "Санкт-Петербург",
	"екб":    "Екатеринбург",
	"екат":   "Екатеринбург",
	"нск":    "Новосибирск",
	"сиб":    "Новосибирск",
	"нино":   "Нижний Новгород",
	"нижний": "Нижний Новгород",
	"владик": "Владивосток",
	"влд":    "Владивосток",
	"челяба": "Челябинск",
	"крас":   "Краснодар",
	"крд":    "Краснодар",
	"кениг":  "Калининград",
	"клд":    "Калининград",
	"рост":   "Ростов-на-Дону",
	"рнд":    "Ростов-на-Дону",
	"севас":  "Севастополь",
	"симфер": "Симферополь",
	"врн":    "Воронеж",
	"крск":   "Красноярск",
	"ярск":   "Красноярск",
	"инно":   "Иннополис",

	// Мир
	"nyc":      "New York",
	"la":       "Los Angeles",
	"l.a.":     "Los Angeles",
	"sf":       "San Francisco",
	"san fran": "San Francisco",
	"frisco":   "San Francisco",
	"philly":   "Philadelphia",
	"vegas":    "Las Vegas",
	"dc":       "Washington",
	"d.c.":     "Washington",
	"nola":     "New Orleans",
	"ldn":      "London",
	"joburg":   "Johannesburg",
	"kl":       "Kuala Lumpur",
	"barna":    "Barcelona",
	"барса":    "Barcelona",
	"dam":      "Amsterdam",
	"a'dam":    "Amsterdam",
	"hk":       "Hong Kong",
}

// ExpandAlias returns full city name if alias exists, otherwise returns original
func ExpandAlias(city string) string {
	lower := strings.ToLower(strings.TrimSpace(city))
	if full, ok := cityAliases[lower]; ok {
		return full
	}
	return city
}

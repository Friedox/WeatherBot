# WeatherDrop Bot

**@WeatherDrop_bot** — inline Telegram бот для получения погоды.

## Использование

В любом чате введите:
```
@WeatherDrop_bot Москва
@WeatherDrop_bot Санкт-Петербург
```

Выберите результат — погода отправится в чат.

## Данные

- Температура
- Описание погоды
- Скорость ветра
- Влажность
- Местное время города

## Запуск

```bash
cp env.example .env
docker-compose up -d
```

## Конфигурация

| Переменная | Описание |
|------------|----------|
| `TELEGRAM_BOT_TOKEN` | Токен бота от @BotFather |
| `OPENWEATHER_API_KEY` | API ключ OpenWeatherMap |
| `CACHE_TTL_MINUTES` | TTL кэша (по умолчанию 10) |

## Лицензия

MIT

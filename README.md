# Green API Test

[![CI](https://github.com/rdmrdev/green-api/actions/workflows/ci.yml/badge.svg)](https://github.com/rdmrdev/green-api/actions/workflows/ci.yml)

## Описание

Веб-приложение для работы с GREEN-API WhatsApp. Реализованы методы:
- `getSettings` - получение настроек инстанса
- `getStateInstance` - получение статуса инстанса
- `sendMessage` - отправка текстового сообщения
- `sendFileByUrl` - отправка файла по URL

## Запуск

### Переменные окружения

Создайте `.env` файл (опционально):
```
# Server Configuration
PORT=8080
SHUTDOWN_TIMEOUT=5s

# API Configuration
API_TIMEOUT=30s
API_BASE_URL=https://api.green-api.com
```

### Без docker

```bash
go run cmd/main.go
```

Сервер запустится на порту 8080 (по умолчанию).

### С docker

```bash
docker build -t green-api . && docker run --rm -p 8080:8080 green-api
```

### Доступ
- Frontend: http://localhost:8080/
- API docs: http://localhost:8080/swagger/index.html
- Health check: http://localhost:8080/health

## Использование

1. Откройте http://localhost:8080/
2. Введите `idInstance` и `apiTokenInstance` из личного кабинета GREEN-API
3. Используйте кнопки для вызова методов API
4. Результат отобразится в поле ответа

## API эндпоинты

- `GET /` - frontend приложение
- `GET /health` - проверка работоспособности
- `GET /swagger/index.html` - api документация
- `POST /api/getSettings` - получить настройки
- `POST /api/getStateInstance` - получить статус
- `POST /api/sendMessage` - отправить сообщение
- `POST /api/sendFileByUrl` - отправить файл

## Структура проекта

```
green-api-test/
├── cmd/
│   └── main.go              # точка входа
├── internal/
│   ├── api/
│   │   ├── greenapi.go      # клиент для GREEN-API
│   │   └── interface.go     # интерфейсы
│   ├── config/
│   │   └── config.go        # конфигурация
│   ├── errors/
│   │   └── errors.go        # типы ошибок
│   ├── handlers/
│   │   └── handlers.go      # http обработчики
│   ├── middleware/
│   │   └── error_handler.go # обработка ошибок
│   └── models/
│       └── requests.go      # модели запросов
├── web/
│   └── index.html           # веб-интерфейс
├── docs/
│   ├── docs.go              # swagger документация
│   ├── swagger.json
│   └── swagger.yaml
├── Dockerfile
├── docker-compose.yml
└── README.md
```

## Тесты

```bash
# Запустить все тесты
go test ./...

# Запустить с coverage
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```
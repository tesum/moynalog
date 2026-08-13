# moynalog

[![CI](https://github.com/tesum/moynalog/actions/workflows/ci.yml/badge.svg)](https://github.com/tesum/moynalog/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/tesum/moynalog)](https://github.com/tesum/moynalog/releases)
[![Go Reference](https://pkg.go.dev/badge/github.com/tesum/moynalog.svg)](https://pkg.go.dev/github.com/tesum/moynalog)
[![License](https://img.shields.io/github/license/tesum/moynalog)](LICENSE)

Go-клиент для неофициального API «Мой налог» (`lknpd.nalog.ru`), используемого
самозанятыми для регистрации дохода и формирования чеков.

## Установка

```bash
go get github.com/tesum/moynalog
```

Чтобы закрепиться на конкретной версии: `go get github.com/tesum/moynalog@v1.2.3`
(версионирование через git-теги, см. [docs/CICD.md](docs/CICD.md)).

## Использование как библиотеки

```go
client, err := moynalog.NewClient(moynalog.DefaultBaseURL, username, password, "")
if err != nil {
    log.Fatal(err)
}

income, err := client.CreateIncome(ctx, 1500.00, "Подписка на 1 месяц")
if err != nil {
    log.Fatal(err)
}
```

`NewClient` сразу выполняет авторизацию. `CreateIncome` автоматически
переавторизуется при истёкшем токене и повторяет запрос при временных
сетевых/серверных ошибках (`ErrRetryable`), не повторяет невосстановимые
ошибки клиента (`ErrClient`).

Четвёртый параметр `NewClient` — необязательный URL прокси (HTTP/HTTPS/SOCKS5),
полезно, если `lknpd.nalog.ru` недоступен напрямую с хостинга.

## Standalone-сервис (quick run)

В `cmd/moynalog-server` — минимальная HTTP-обёртка над клиентом с одним
эндпоинтом создания чека. Позволяет пользоваться клиентом из любого языка
через HTTP, без встраивания Go-кода в проект.

```bash
cp .env.sample .env    # заполнить MOYNALOG_USERNAME / MOYNALOG_PASSWORD
set -a; source .env; set +a
go run ./cmd/moynalog-server
```

Эндпоинты:

- `GET /healthz` — проверка живости, отдаёт `{"status":"ok","version":"..."}`.
- `POST /income` — создать чек.

  ```bash
  curl -X POST localhost:8080/income \
    -H 'Content-Type: application/json' \
    -d '{"amount": 1500.00, "comment": "Подписка на 1 месяц"}'
  ```

  Ответ `201` с телом `CreateIncomeResponse`, либо `400`/`401`/`502` с
  `{"error": "..."}` в зависимости от типа ошибки (`ErrClient` → 400,
  `ErrAuth` → 401, прочее → 502).

## Деплой и CI/CD

Готовый Docker-образ, кросс-платформенные бинарники, релизный пайплайн и
варианты установки на другую машину — см. [docs/CICD.md](docs/CICD.md).

## Переменные окружения сервиса

| Переменная            | Обязательна | Описание                                   |
|------------------------|-------------|---------------------------------------------|
| `MOYNALOG_USERNAME`    | да          | логин самозанятого                          |
| `MOYNALOG_PASSWORD`    | да          | пароль                                      |
| `MOYNALOG_URL`         | нет         | базовый URL API (по умолчанию prod)         |
| `MOYNALOG_PROXY_URL`   | нет         | прокси для запросов к API                   |
| `LISTEN_ADDR`          | нет         | адрес сервера (по умолчанию `:8080`)        |

## Тесты

```bash
go test ./...
```

# CI/CD и деплой

## CI

`.github/workflows/ci.yml` — на каждый push/PR:

- `gofmt` (проверка форматирования)
- `go vet`
- `golangci-lint`
- `go test -race`
- сборка бинарника (`go build ./...`)
- сборка Docker-образа (`docker build .`)
- `goreleaser check` — валидация `.goreleaser.yaml`

## Release

`.github/workflows/release.yml` — триггерится push'ем git-тега вида `vX.Y.Z`:

[GoReleaser](https://goreleaser.com) (конфиг — `.goreleaser.yaml`):

- собирает кросс-платформенные бинарники (linux/darwin/windows, amd64/arm64);
- публикует их и автосгенерированный changelog в GitHub Release;
- собирает мультиарх Docker-образ (`linux/amd64` + `linux/arm64`, через
  `Dockerfile.goreleaser` — минимальный `distroless/static` поверх уже
  собранного бинарника) и пушит в `ghcr.io/tesum/moynalog` с тегами
  `:vX.Y.Z` и `:latest`.

Выполняется целиком на раннерах GitHub Actions — на локальной машине для
релиза не нужно ничего, кроме `git`.

### Выпустить новую версию

```bash
git tag v1.0.0
git push origin v1.0.0
```

Модуль версионируется через git-теги в формате [SemVer](https://semver.org/)
(`vMAJOR.MINOR.PATCH`) — стандартный механизм версионирования Go-модулей,
отдельной сборки для `go get` не требует. Список версий:
[releases](https://github.com/tesum/moynalog/releases).

### Разовая настройка репозитория

Чтобы `release.yml` мог пушить образы в GHCR, у `GITHUB_TOKEN` должны быть
права на запись в packages: Settings → Actions → General → Workflow
permissions → **Read and write permissions**.

## Деплой на другую машину

Сервис (`cmd/moynalog-server`) — статический Go-бинарник без внешних
зависимостей, поэтому подходит любой из вариантов:

### Готовый образ из GHCR (проще всего)

```bash
docker run -d --name moynalog-server -p 8080:8080 \
  -e MOYNALOG_USERNAME=... -e MOYNALOG_PASSWORD=... \
  ghcr.io/tesum/moynalog:latest   # или конкретный тег, напр. :v1.2.3
```

### Docker / docker-compose из исходников

```bash
cp .env.sample .env    # заполнить MOYNALOG_USERNAME / MOYNALOG_PASSWORD
docker compose up -d --build
```

`docker-compose.yml` собирает образ из `Dockerfile` (multi-stage,
`distroless/static` в финале — без shell, минимальный attack surface) и
пробрасывает порт `8080`. Достаточно скопировать репозиторий (или просто
`Dockerfile` + `docker-compose.yml` + `.env`) на целевую машину с Docker.

### Готовый бинарник из GitHub Releases

Под linux/darwin/windows (amd64/arm64) публикуются на каждый релиз в
[GitHub Releases](https://github.com/tesum/moynalog/releases) — скачать и
запустить, кросс-компилировать вручную не нужно.

### Кросс-компиляция вручную (без Docker и без релиза)

```bash
GOOS=linux GOARCH=amd64 go build -o moynalog-server ./cmd/moynalog-server
scp moynalog-server user@remote-host:/opt/moynalog/
```

На удалённой машине достаточно `.env` (или экспортированных переменных
окружения) рядом с бинарником — Go-рантайм не нужен, зависимостей нет.
Сервис корректно обрабатывает `SIGTERM`/`SIGINT` (graceful shutdown с
таймаутом 10с), что делает его совместимым с systemd/docker/k8s без
дополнительной настройки.

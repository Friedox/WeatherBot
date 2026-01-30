# syntax=docker/dockerfile:1

# ============ Build stage ============
FROM golang:1.21-alpine AS build

WORKDIR /app

# Зависимости (кэшируется)
COPY go.mod go.sum ./
RUN go mod download

# Исходный код
COPY . .

# Сборка статического бинарника
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /bot ./cmd/bot

# ============ Test stage ============
FROM build AS test
RUN go test -v ./...

# ============ Production stage ============
FROM gcr.io/distroless/static:nonroot AS production

COPY --from=build /bot /bot

USER nonroot:nonroot

ENTRYPOINT ["/bot"]

# Imagem de produção da API.
# 1ª etapa compila; a 2ª leva só o binário — imagem final pequena (~20 MB).

FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /api .

FROM alpine:3.20
# Certificados (para o SMTP do Gmail) e fuso de Brasília nos logs.
RUN apk add --no-cache ca-certificates tzdata && adduser -D -H api
ENV TZ=America/Sao_Paulo
COPY --from=build /api /usr/local/bin/api
USER api
EXPOSE 8080
CMD ["api"]

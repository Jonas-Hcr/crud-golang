# Dockerfile para o projeto Go com PostgreSQL

# Etapa 1: Build
FROM golang:1.25.1 AS builder

# Definir o diretório de trabalho dentro do contêiner
WORKDIR /app

# Copiar os arquivos go.mod e go.sum e baixar as dependências
COPY go.mod go.sum ./
RUN go mod download

# Copiar o código-fonte para o contêiner
COPY . .

# Compilar o binário
RUN go build -o main cmd/api/main.go

# Etapa 2: Runtime
FROM debian:bullseye-slim

# Instalar dependências necessárias
RUN apt-get update && apt-get install -y \
    ca-certificates && \
    rm -rf /var/lib/apt/lists/*

# Definir o diretório de trabalho
WORKDIR /root/

# Copiar o binário compilado da etapa de build
COPY --from=builder /app/main .

# Expor a porta da aplicação
EXPOSE 8080

# Comando para iniciar a aplicação
CMD ["./main"]

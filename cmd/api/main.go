package main

import (
	"log"

	"github.com/Jonas-Hcr/crud-golang.git/internal/database"
	"github.com/Jonas-Hcr/crud-golang.git/internal/vehicles"
	"github.com/gin-gonic/gin"
)

func main() {
	// Configurar string de conexão
	connString := "postgres://postgres:postgres@postgres:5432/crud_golang?sslmode=disable"

	// Inicializar conexão com o banco de dados
	db := database.NewConnection(connString)
	if db == nil {
		log.Fatal("Falha ao conectar ao banco de dados")
	}

	// Criar repositório de veículos
	repo := vehicles.Repository{DB: db}

	// Configurar rotas
	r := gin.Default()
	vehicles.SetRoutes(r, &repo)

	r.Run(":8080") // listen and serve on
}
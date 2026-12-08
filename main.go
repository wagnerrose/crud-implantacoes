package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"crud-implantacoes/database"
	"crud-implantacoes/handlers"
	"crud-implantacoes/imports"
)

func main() {

	database.Connect()

	err := imports.ImportarExcel(
		"uploads/Controle Implantação - Clientes Governo.xlsx",
	)

	if err != nil {
		log.Println(err)
	}

	r := gin.Default()

	r.LoadHTMLGlob("templates/*")

	r.GET("/", handlers.Listar)

	r.POST("/novo", handlers.Novo)

	r.GET("/editar/:id", handlers.Editar)

	r.POST("/atualizar/:id", handlers.Atualizar)

	r.GET("/excluir/:id", handlers.Excluir)

	r.Run(":8080")
}

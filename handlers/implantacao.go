package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"crud-implantacoes/database"
	"crud-implantacoes/models"
)

func Listar(c *gin.Context) {

	var implantacoes []models.Implantacao

	database.DB.Order("cliente").
		Find(&implantacoes)

	c.HTML(
		http.StatusOK,
		"index.html",
		gin.H{
			"dados": implantacoes,
		},
	)
}

func Novo(c *gin.Context) {

	var imp models.Implantacao

	c.ShouldBind(&imp)

	database.DB.Create(&imp)

	c.Redirect(
		http.StatusFound,
		"/",
	)
}

func Editar(c *gin.Context) {

	id := c.Param("id")

	var imp models.Implantacao

	database.DB.First(&imp, id)

	c.HTML(
		http.StatusOK,
		"editar.html",
		gin.H{
			"item": imp,
		},
	)
}

func Atualizar(c *gin.Context) {

	id := c.Param("id")

	var imp models.Implantacao

	database.DB.First(&imp, id)

	c.ShouldBind(&imp)

	database.DB.Save(&imp)

	c.Redirect(
		http.StatusFound,
		"/",
	)
}

func Excluir(c *gin.Context) {

	id := c.Param("id")

	database.DB.Delete(
		&models.Implantacao{},
		id,
	)

	c.Redirect(
		http.StatusFound,
		"/",
	)
}

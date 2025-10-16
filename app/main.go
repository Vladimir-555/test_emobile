package main

import (
	"html/template"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"

	"emobile/config"
	"emobile/db"
	_ "emobile/docs" // Swagger docs
	"emobile/route"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func main() {
	config.Load()

	database := db.Connect()
	defer database.Close()

	r := gin.Default()

	// Swagger UI
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// HTML шаблон
	tmpl := template.Must(template.ParseFiles("templates/index.html"))
	r.GET("/", func(c *gin.Context) {
		tmpl.Execute(c.Writer, nil)
	})

	// Регистрация маршрутов
	route.Register(r, database)

	r.Run(":8080")
}

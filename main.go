package main

import (
	"github.com/Hello256World/shop-api/database"
	"github.com/Hello256World/shop-api/database/migrate"
	_ "github.com/Hello256World/shop-api/docs"
	"github.com/Hello256World/shop-api/initializers"
	"github.com/Hello256World/shop-api/routes"
	"github.com/Hello256World/shop-api/utils"
	"github.com/gin-gonic/gin"
)

func init() {
	initializers.LoadEnvVariables()
	database.Init()
	migrate.Init()
}

// @title Shop API
// @version 2.0
// @description This is the API documentation for the Shop project.

// @securityDefinitions.apiKey JWT
// @in header
// @name Authorization

// @host localhost:8080
// @BasePath /v1

// @schemes http
func main() {
	server := gin.Default()
	utils.Validation()
	routes.RegisterRouter(server, database.DB)
	server.Run()
}

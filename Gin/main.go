package main

import (
	"fmt"
	"os"

	"gin-api-service/api/v1/router"
	"gin-api-service/cmd"
	"gin-api-service/config"
	"gin-api-service/provider"
	"gin-api-service/support/constant"
	"gin-api-service/support/middleware"

	"github.com/gin-gonic/gin"
	"github.com/samber/do"
	"gorm.io/gorm"
)

func main() {
	// Setting Up Dependencies
	var injector = do.New()
	provider.SetupDependencies(injector)

	db := do.MustInvokeNamed[*gorm.DB](injector, constant.DBInjectorKey)
	defer config.DBClose(db)

	// Handling CLI Commands
	cmd.Execute(db)

	// Setting Up Server
	server := gin.Default()
	server.Use(
		middleware.ErrorHandler(),
	)

	// Setting Up Routes
	router.AlbumRouter(server, injector)

	// Running in localhost:8080
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	err := server.Run(":" + port)
	if err != nil {
		fmt.Println("Server failed to start: ", err)
		return
	}
}

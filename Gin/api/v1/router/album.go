package router

import (
	"gin-api-service/api/v1/controller"

	"github.com/samber/do"

	"github.com/gin-gonic/gin"
)

func AlbumRouter(router *gin.Engine, injector *do.Injector) {
	albumC := do.MustInvoke[controller.AlbumController](injector)

	albumRoutes := router.Group("/api/v1/album")
	{
		albumRoutes.GET("", albumC.GetAllAlbums)
		albumRoutes.GET("/:id", albumC.GetAlbumByID)
		albumRoutes.POST("", albumC.CreateAlbum)
	}
}

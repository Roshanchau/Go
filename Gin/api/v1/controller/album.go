package controller

import (
	"errors"
	"net/http"

	"gin-api-service/core/helper/dto"
	errs "gin-api-service/core/helper/errors"
	"gin-api-service/core/helper/messages"
	"gin-api-service/service"
	"gin-api-service/support/base"

	"github.com/gin-gonic/gin"
)

type albumController struct {
	albumService service.AlbumService
}

type AlbumController interface {
	CreateAlbum(ctx *gin.Context)
	GetAllAlbums(ctx *gin.Context)
	GetAlbumByID(ctx *gin.Context)
}

func NewAlbumController(albumS service.AlbumService) AlbumController {
	return &albumController{
		albumService: albumS,
	}
}

func (ac *albumController) CreateAlbum(ctx *gin.Context) {
	HandleCreate(ctx, dto.AlbumCreateRequest{}, ac.albumService.CreateNewAlbum,
		messages.MsgAlbumCreateSuccess, messages.MsgAlbumCreateFailed)
}

func (ac *albumController) GetAllAlbums(ctx *gin.Context) {
	HandleGetAll(ctx, dto.AlbumGetsRequest{}, ac.albumService.GetAllAlbums,
		messages.MsgAlbumsFetchSuccess, messages.MsgAlbumsFetchFailed)
}
func (ac *albumController) GetAlbumByID(ctx *gin.Context) {
	id := ctx.Param("album_id")

	album, err := ac.albumService.GetAlbumByID(ctx, id)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, errs.ErrAlbumNotFound) {
			status = http.StatusNotFound
		}
		_ = ctx.Error(base.NewAppError(status, messages.MsgAlbumFetchFailed, err))
		return
	}

	ctx.JSON(http.StatusOK, base.CreateSuccessResponse(
		messages.MsgAlbumFetchSuccess,
		http.StatusOK, album,
	))
}

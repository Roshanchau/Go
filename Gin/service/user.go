package service

import (
	"context"

	"gin-api-service/core/entity"
	"gin-api-service/core/helper/dto"
	queryiface "gin-api-service/core/interface/query"
	repositoryiface "gin-api-service/core/interface/repository"
	"gin-api-service/support/base"
)

type albumService struct {
	albumRepository repositoryiface.AlbumRepository
	albumQuery      queryiface.AlbumQuery
}

type AlbumService interface {
	CreateNewAlbum(ctx context.Context, req dto.AlbumCreateRequest) (dto.AlbumResponse, error)
	GetAllAlbums(ctx context.Context, req dto.AlbumGetsRequest) ([]dto.AlbumResponse, base.PaginationResponse, error)
	GetAlbumByID(ctx context.Context, id string) (dto.AlbumResponse, error)
}

func NewAlbumService(albumR repositoryiface.AlbumRepository, albumQ queryiface.AlbumQuery) AlbumService {
	return &albumService{albumRepository: albumR, albumQuery: albumQ}
}

func (sv *albumService) CreateNewAlbum(ctx context.Context, req dto.AlbumCreateRequest) (dto.AlbumResponse, error) {
	album := entity.Album{
		Title:  req.Title,
		Artist: req.Artist,
		Price:  req.Price,
	}

	newAlbum, err := sv.albumRepository.CreateNewAlbum(ctx, nil, album)
	if err != nil {
		return dto.AlbumResponse{}, err
	}

	return toAlbumResponse(newAlbum), nil
}

func (sv *albumService) GetAllAlbums(ctx context.Context, req dto.AlbumGetsRequest) ([]dto.AlbumResponse, base.PaginationResponse, error) {
	albums, pageMeta, err := sv.albumQuery.GetAllAlbums(ctx, req)
	if err != nil {
		return nil, base.PaginationResponse{}, err
	}

	res := make([]dto.AlbumResponse, 0, len(albums))
	for _, album := range albums {
		res = append(res, toAlbumResponse(album))
	}

	return res, pageMeta, nil
}

func (sv *albumService) GetAlbumByID(ctx context.Context, id string) (dto.AlbumResponse, error) {
	album, err := sv.albumQuery.GetAlbumByID(ctx, id) // changed: query, not repository
	if err != nil {
		return dto.AlbumResponse{}, err
	}

	return toAlbumResponse(album), nil
}

// converts a database entity into the shape sent to the client
func toAlbumResponse(album entity.Album) dto.AlbumResponse {
	return dto.AlbumResponse{
		ID:     album.ID.String(),
		Title:  album.Title,
		Artist: album.Artist,
		Price:  album.Price,
	}
}

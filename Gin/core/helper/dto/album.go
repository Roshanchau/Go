package dto

import "gin-api-service/support/base"

type (
	// body for POST /albums
	AlbumCreateRequest struct {
		Title  string  `json:"title" binding:"required"`
		Artist string  `json:"artist" binding:"required"`
		Price  float64 `json:"price" binding:"gte=0"`
	}

	// query params for GET /albums?page=1&search=...
	AlbumGetsRequest struct {
		base.PaginationRequest
		Search string `form:"search"`
		Artist string `form:"artist"`
	}

	// what the API sends back
	AlbumResponse struct {
		ID     string  `json:"id"`
		Title  string  `json:"title"`
		Artist string  `json:"artist"`
		Price  float64 `json:"price"`
	}
)

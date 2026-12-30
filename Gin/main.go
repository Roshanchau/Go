package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// album represents data about a record album.

type album struct {
	ID     string  `json:"id"` //the json:"id" is a json tag and when returning a json response it returns id not ID
	Title  string  `json:"title"`
	Artist string  `json:"artist"`
	Price  float64 `json:"price"`
}

// albums slice to seed record album data.

var albums = []album{
	{ID: "1", Title: "Blue Train", Artist: "John Coltrane", Price: 56.99},
	{ID: "2", Title: "Jeru", Artist: "Gerry Mulligan", Price: 17.99},
	{ID: "3", Title: "Sarah Vaughan and Clifford Brown", Artist: "Sarah Vaughan", Price: 39.99},
}

func main() {
	router := gin.Default()
	router.GET("/album", getAlbums)
	router.POST("/album", postAlbums)
	router.GET("/album/:id", getAlbumById)

	router.Run("localhost:8080")
}

// get albums responds with the list of all albums as json
func getAlbums(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, albums)
}

// post albums adds an album from JSON recieved in the request body.

func postAlbums(c *gin.Context) {
	var newAlbum album

	// call BindJSON to bind the received json from request body to the newAlbum structure

	if err := c.BindJSON(&newAlbum); err != nil {
		return
	}

	// add the new album to the slice
	albums = append(albums, newAlbum)

	c.IndentedJSON(http.StatusCreated, newAlbum)
}

func getAlbumById(c *gin.Context) {
	id := c.Param("id")

	// looop thourhg the slice of albums, looking for the album whose id is provided in the params
	for _, a := range albums {
		if a.ID == id {
			c.IndentedJSON(http.StatusOK, a)
			return
		}
	}
	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "adlbum not found"})
}

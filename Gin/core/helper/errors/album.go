package errs

import "errors"

var (
	ErrAlbumNotFound      = errors.New("album not found")
	ErrAlbumAlreadyExists = errors.New("album with this title and artist already exists")
)

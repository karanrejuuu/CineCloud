package services

// StorageService isolates poster URL resolution so remote URLs can later be
// replaced by S3 object URLs without changing handlers or templates.
type StorageService interface {
	PosterURL(source string) string
}

type RemoteURLStorageService struct{}

func (RemoteURLStorageService) PosterURL(source string) string {
	return source
}

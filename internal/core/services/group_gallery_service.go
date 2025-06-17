// File: j-ticketing/internal/core/services/group_gallery_service.go
package service

import (
	"j-ticketing/internal/db/repositories"
	"os"
	"path/filepath"
)

type GroupGalleryService struct {
	groupGalleryRepo *repositories.GroupGalleryRepository
}

func NewGroupGalleryService(groupGalleryRepo *repositories.GroupGalleryRepository) *GroupGalleryService {
	return &GroupGalleryService{
		groupGalleryRepo: groupGalleryRepo,
	}
}

func (s *GroupGalleryService) GetImageInfo(uniqueExtension string) (string, string, error) {
	contentType, err := s.groupGalleryRepo.GetContentTypeByUniqueExtension(uniqueExtension)
	if err != nil {
		return "", "", err
	}

	if contentType == "" {
		return "", "", err
	}

	storagePath := os.Getenv("GROUP_GALLERY_STORAGE_PATH")

	// Validate that the file exists
	filePath := filepath.Join(storagePath, uniqueExtension)
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return "", "", err
	}

	return contentType, filePath, nil
}

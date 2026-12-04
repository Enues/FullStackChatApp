package services

import (
	"bytes"
	"chatApp/repository"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
)

var ErrInvalidImage = errors.New("invalid image file")

var allowedImageExtensions = map[string]string{
	"image/png":  ".png",
	"image/jpeg": ".jpg",
	"image/gif":  ".gif",
	"image/webp": ".webp",
}

func SignInNewUser(name string, file multipart.File) error {
	// Sniff the first 512 bytes to ensure this is a safe raster image.
	header := make([]byte, 512)
	n, err := io.ReadFull(file, header)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		fmt.Println("failed to read uploaded image:", err)
		return err
	}
	if n == 0 {
		return ErrInvalidImage
	}
	header = header[:n]

	contentType := http.DetectContentType(header)
	ext, ok := allowedImageExtensions[contentType]
	if !ok {
		return ErrInvalidImage
	}

	// Ensure uploads directory exists.
	if err := os.MkdirAll("./uploads", 0755); err != nil {
		fmt.Println("failed to create uploads directory:", err)
		return err
	}

	newFile, err := os.CreateTemp("./uploads", "image*"+ext)
	if err != nil {
		fmt.Println("failed to create the image:", err)
		return err
	}
	tempPath := newFile.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tempPath)
		}
	}()

	// Copy the sniffed header and the remaining uploaded image bytes.
	if _, err := io.Copy(newFile, io.MultiReader(bytes.NewReader(header), file)); err != nil {
		_ = newFile.Close()
		fmt.Println("failed to copy image data:", err)
		return err
	}

	if err := newFile.Close(); err != nil {
		fmt.Println("failed to close image file:", err)
		return err
	}

	// Store just the filename; the Go server serves it at /uploads/<filename>.
	if err := repository.SaveUserInDB(name, filepath.Base(tempPath)); err != nil {
		return err
	}

	cleanup = false
	return nil
}

func VerifyIfUserIsSignedUp(name string) (*repository.UserNameAndPfp, error) {
	return repository.VerifyIfUserIsSignedUp(name)
}

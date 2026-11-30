package services

import (
	"chatApp/repository"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
)

func SignInNewUser(name string, file *multipart.File) (res bool) {
	// Ensure uploads directory exists.
	os.MkdirAll("./uploads", 0755)

	newFile, err := os.CreateTemp("./uploads/", "image*.png")
	if err != nil {
		fmt.Println("failed to create the image")
		return false
	}
	defer newFile.Close()

	// Copy the uploaded image into the new file.
	_, err = io.Copy(newFile, *file)
	if err != nil {
		fmt.Println("failed to copy image data")
		return false
	}

	// Store just the filename; the Go server serves it at /uploads/<filename>.
	savedOk := repository.SaveUserInDB(name, filepath.Base(newFile.Name()))
	if !savedOk {
		// Clean up the file if DB insert failed.
		os.Remove(newFile.Name())
		return false
	}

	return true
}

func VerifyIfUserIsSignedUp(name string) *repository.UserNameAndPfp {
	res := repository.VerifyIfUserIsSignedUp(name)
	return res
}

package controller

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"image/jpeg"
	"image/png"
	"io"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/gin-gonic/gin"
	"golang.org/x/image/webp"
)

const (
	ProjectImageInvalidRequestMessage        = "Invalid project image request"
	ProjectImageUnsupportedTypeMessage       = "Project images must be JPEG, PNG, or WebP"
	ProjectImageEmptyMessage                 = "Project image file is empty"
	ProjectImageTooLargeMessage              = "Project image must be 5 MiB or smaller"
	ProjectImageMultipleFilesMessage         = "Only one project image can be uploaded at a time"
	ProjectImageInvalidFilenameMessage       = "Invalid project image filename"
	ProjectImageNotFoundMessage              = "Project image not found"
	ProjectImageUploadFailedMessage          = "Project image upload failed"
	projectImageUploadFieldName              = "file"
	projectImageMaxBytes               int64 = 5 << 20
	projectImageMaxUploadBytes         int64 = projectImageMaxBytes + (1 << 20)
)

var projectImageFilenamePattern = regexp.MustCompile(`^[0-9a-f]{32}\.(jpg|png|webp)$`)
var errUnsupportedProjectImage = errors.New("unsupported project image")

type projectImageUploadResponse struct {
	Url string `json:"url"`
}

func UploadProjectImage(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, projectImageMaxUploadBytes)
	reader, err := c.Request.MultipartReader()
	if err != nil {
		common.ApiErrorStatus(c, http.StatusBadRequest, common.NewMessage(ProjectImageInvalidRequestMessage))
		return
	}

	var imageData []byte
	for {
		part, nextErr := reader.NextPart()
		if nextErr == io.EOF {
			break
		}
		if nextErr != nil {
			common.ApiErrorStatus(c, http.StatusBadRequest, common.NewMessage(ProjectImageInvalidRequestMessage))
			return
		}

		rawFilename, filenameErr := multipartFilename(part.Header.Get("Content-Disposition"))
		if filenameErr != nil {
			_ = part.Close()
			common.ApiErrorStatus(c, http.StatusBadRequest, common.NewMessage(ProjectImageInvalidFilenameMessage))
			return
		}
		if rawFilename == "" {
			_ = part.Close()
			continue
		}
		if imageData != nil {
			_ = part.Close()
			common.ApiErrorStatus(c, http.StatusBadRequest, common.NewMessage(ProjectImageMultipleFilesMessage))
			return
		}
		if !safeOriginalProjectImageFilename(rawFilename) {
			_ = part.Close()
			common.ApiErrorStatus(c, http.StatusBadRequest, common.NewMessage(ProjectImageInvalidFilenameMessage))
			return
		}

		imageData, err = io.ReadAll(io.LimitReader(part, projectImageMaxBytes+1))
		_ = part.Close()
		if err != nil {
			common.ApiErrorStatus(c, http.StatusBadRequest, common.NewMessage(ProjectImageInvalidRequestMessage))
			return
		}
		if len(imageData) == 0 {
			common.ApiErrorStatus(c, http.StatusBadRequest, common.NewMessage(ProjectImageEmptyMessage))
			return
		}
		if int64(len(imageData)) > projectImageMaxBytes {
			common.ApiErrorStatus(c, http.StatusRequestEntityTooLarge, common.NewMessage(ProjectImageTooLargeMessage))
			return
		}
	}

	if len(imageData) == 0 {
		common.ApiErrorStatus(c, http.StatusBadRequest, common.NewMessage(ProjectImageInvalidRequestMessage))
		return
	}
	_, extension, err := validateProjectImage(imageData)
	if err != nil {
		common.ApiErrorStatus(c, http.StatusUnsupportedMediaType, common.NewMessage(ProjectImageUnsupportedTypeMessage))
		return
	}
	filename, err := storeProjectImage(imageData, extension)
	if err != nil {
		common.SysError(common.LogText("failed to store project image: %s", err.Error()))
		common.ApiErrorStatus(c, http.StatusInternalServerError, common.NewMessage(ProjectImageUploadFailedMessage))
		return
	}

	common.ApiSuccess(c, projectImageUploadResponse{
		Url: "/api/project-images/" + filename,
	})
}

func GetProjectImage(c *gin.Context) {
	filename := c.Param("filename")
	if !safeStoredProjectImageFilename(filename) {
		common.ApiErrorStatus(c, http.StatusBadRequest, common.NewMessage(ProjectImageInvalidFilenameMessage))
		return
	}
	imagePath, err := projectImagePath(filename)
	if err != nil {
		common.ApiErrorStatus(c, http.StatusNotFound, common.NewMessage(ProjectImageNotFoundMessage))
		return
	}
	info, err := os.Lstat(imagePath)
	if err != nil || !info.Mode().IsRegular() || info.Size() > projectImageMaxBytes {
		common.ApiErrorStatus(c, http.StatusNotFound, common.NewMessage(ProjectImageNotFoundMessage))
		return
	}
	data, err := os.ReadFile(imagePath)
	if err != nil {
		common.ApiErrorStatus(c, http.StatusNotFound, common.NewMessage(ProjectImageNotFoundMessage))
		return
	}
	contentType, _, err := validateProjectImage(data)
	if err != nil {
		common.ApiErrorStatus(c, http.StatusNotFound, common.NewMessage(ProjectImageNotFoundMessage))
		return
	}

	c.Header("Cache-Control", "private, max-age=31536000, immutable")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, contentType, data)
}

func multipartFilename(contentDisposition string) (string, error) {
	if strings.TrimSpace(contentDisposition) == "" {
		return "", nil
	}
	_, params, err := mime.ParseMediaType(contentDisposition)
	if err != nil {
		return "", err
	}
	return params["filename"], nil
}

func safeOriginalProjectImageFilename(filename string) bool {
	normalized := strings.ReplaceAll(strings.TrimSpace(filename), `\`, "/")
	if normalized == "" || normalized == "." || normalized == ".." {
		return false
	}
	return path.Base(normalized) == normalized && filepath.Base(filename) == filename
}

func safeStoredProjectImageFilename(filename string) bool {
	if filename == "" || filename == "." || filename == ".." {
		return false
	}
	if filepath.Base(filename) != filename || path.Base(filename) != filename {
		return false
	}
	return projectImageFilenamePattern.MatchString(filename)
}

func validateProjectImage(data []byte) (string, string, error) {
	if len(data) == 0 {
		return "", "", io.ErrUnexpectedEOF
	}
	contentType := http.DetectContentType(data)
	switch contentType {
	case "image/jpeg":
		if _, err := jpeg.DecodeConfig(bytes.NewReader(data)); err != nil {
			return "", "", err
		}
		return contentType, ".jpg", nil
	case "image/png":
		if _, err := png.DecodeConfig(bytes.NewReader(data)); err != nil {
			return "", "", err
		}
		if isAnimatedPNG(data) {
			return "", "", errUnsupportedProjectImage
		}
		return contentType, ".png", nil
	case "image/webp":
		if _, err := webp.DecodeConfig(bytes.NewReader(data)); err != nil {
			return "", "", err
		}
		if isAnimatedWebP(data) {
			return "", "", errUnsupportedProjectImage
		}
		return contentType, ".webp", nil
	default:
		return "", "", errUnsupportedProjectImage
	}
}

func isAnimatedPNG(data []byte) bool {
	if len(data) < 8 || !bytes.Equal(data[:8], []byte("\x89PNG\r\n\x1a\n")) {
		return false
	}
	for offset := 8; offset+12 <= len(data); {
		length := int(binary.BigEndian.Uint32(data[offset : offset+4]))
		if length < 0 || offset+12+length > len(data) {
			return false
		}
		if string(data[offset+4:offset+8]) == "acTL" {
			return true
		}
		offset += 12 + length
	}
	return false
}

func isAnimatedWebP(data []byte) bool {
	if len(data) < 12 || string(data[:4]) != "RIFF" || string(data[8:12]) != "WEBP" {
		return false
	}
	for offset := 12; offset+8 <= len(data); {
		length := int(binary.LittleEndian.Uint32(data[offset+4 : offset+8]))
		if length < 0 || offset+8+length > len(data) {
			return false
		}
		chunkType := string(data[offset : offset+4])
		switch chunkType {
		case "ANIM", "ANMF":
			return true
		case "VP8X":
			if length > 0 && data[offset+8]&0x02 != 0 {
				return true
			}
		}
		offset += 8 + length + length&1
	}
	return false
}

func storeProjectImage(data []byte, extension string) (string, error) {
	directory, err := projectImageDirectory()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(directory, 0o750); err != nil {
		return "", err
	}

	for range 5 {
		filename, err := randomProjectImageFilename(extension)
		if err != nil {
			return "", err
		}
		imagePath := filepath.Join(directory, filename)
		file, err := os.OpenFile(imagePath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o640)
		if os.IsExist(err) {
			continue
		}
		if err != nil {
			return "", err
		}
		_, writeErr := file.Write(data)
		closeErr := file.Close()
		if writeErr != nil {
			_ = os.Remove(imagePath)
			return "", writeErr
		}
		if closeErr != nil {
			_ = os.Remove(imagePath)
			return "", closeErr
		}
		return filename, nil
	}
	return "", os.ErrExist
}

func randomProjectImageFilename(extension string) (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(value[:]) + extension, nil
}

func projectImagePath(filename string) (string, error) {
	directory, err := projectImageDirectory()
	if err != nil {
		return "", err
	}
	imagePath := filepath.Join(directory, filename)
	relative, err := filepath.Rel(directory, imagePath)
	if err != nil || filepath.IsAbs(relative) || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", os.ErrPermission
	}
	return imagePath, nil
}

func projectImageDirectory() (string, error) {
	directory := strings.TrimSpace(os.Getenv("PROJECT_IMAGE_DIR"))
	if directory == "" {
		directory = filepath.Join("data", "project-images")
	}
	return filepath.Abs(directory)
}

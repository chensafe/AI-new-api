package controller

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image/jpeg"
	"image/png"
	"io"
	"mime"
	"net/http"
	"path"
	"path/filepath"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
	"golang.org/x/image/webp"
)

const (
	ProjectImageInvalidRequestMessage     = "Invalid project image request"
	ProjectImageUnsupportedTypeMessage    = "Project images must be JPEG, PNG, or WebP"
	ProjectImageEmptyMessage              = "Project image file is empty"
	ProjectImageTooLargeMessage           = "Project image must be 5 MiB or smaller"
	ProjectImageDimensionsTooLargeMessage = "Project image dimensions are too large"
	ProjectImageMultipleFilesMessage      = "Only one project image can be uploaded at a time"
	ProjectImageInvalidFieldMessage       = "Project image multipart field must be named file"
	ProjectImageInvalidFilenameMessage    = "Invalid project image filename"
	ProjectImageNotFoundMessage           = "Project image not found"
	ProjectImageStorageUnavailableMessage = "Project image storage is unavailable"
	projectImageUploadFieldName           = "file"
)

var errUnsupportedProjectImage = errors.New("unsupported project image")

type projectImageUploadResponse struct {
	Url string `json:"url"`
}

func UploadProjectImage(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, service.ProjectImageMaxUploadBytes)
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
		if part.FormName() != projectImageUploadFieldName {
			_ = part.Close()
			common.ApiErrorStatus(c, http.StatusBadRequest, common.NewMessage(ProjectImageInvalidFieldMessage))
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
			common.ApiErrorStatus(c, http.StatusBadRequest, common.NewMessage(ProjectImageInvalidRequestMessage))
			return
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

		imageData, err = io.ReadAll(io.LimitReader(part, service.ProjectImageMaxBytes+1))
		_ = part.Close()
		if err != nil {
			common.ApiErrorStatus(c, http.StatusBadRequest, common.NewMessage(ProjectImageInvalidRequestMessage))
			return
		}
		if len(imageData) == 0 {
			common.ApiErrorStatus(c, http.StatusBadRequest, common.NewMessage(ProjectImageEmptyMessage))
			return
		}
		if int64(len(imageData)) > service.ProjectImageMaxBytes {
			common.ApiErrorStatus(c, http.StatusRequestEntityTooLarge, common.NewMessage(ProjectImageTooLargeMessage))
			return
		}
	}

	if len(imageData) == 0 {
		common.ApiErrorStatus(c, http.StatusBadRequest, common.NewMessage(ProjectImageInvalidRequestMessage))
		return
	}
	contentType, extension, width, height, err := validateProjectImage(imageData)
	if err != nil {
		common.ApiErrorStatus(c, http.StatusUnsupportedMediaType, common.NewMessage(ProjectImageUnsupportedTypeMessage))
		return
	}
	if width > service.ProjectImageMaxDimension ||
		height > service.ProjectImageMaxDimension ||
		int64(width)*int64(height) > service.ProjectImageMaxPixels {
		common.ApiErrorStatus(c, http.StatusUnprocessableEntity, common.NewMessage(ProjectImageDimensionsTooLargeMessage))
		return
	}

	filename, err := service.StoreProjectImageFile(imageData, extension)
	if err != nil {
		writeProjectImageStorageError(c, err)
		return
	}
	upload := model.ProjectImageUpload{
		UploaderId: c.GetInt("id"),
		Filename:   filename,
		Size:       int64(len(imageData)),
		MimeType:   contentType,
		Width:      width,
		Height:     height,
		Status:     model.ProjectImageUploadStatusPending,
	}
	if err := model.CreateProjectImageUpload(&upload); err != nil {
		_ = service.DeleteProjectImageFile(filename)
		writeProjectImageStorageError(c, err)
		return
	}

	common.ApiSuccess(c, projectImageUploadResponse{
		Url: service.ProjectImageURL(filename),
	})
}

func GetProjectImage(c *gin.Context) {
	filename := c.Param("filename")
	if !service.IsProjectImageFilename(filename) {
		common.ApiErrorStatus(c, http.StatusBadRequest, common.NewMessage(ProjectImageInvalidFilenameMessage))
		return
	}
	file, _, err := service.OpenProjectImageFile(filename)
	if err != nil {
		if errors.Is(err, service.ErrProjectImageUntrustedDir) {
			writeProjectImageStorageError(c, err)
			return
		}
		common.ApiErrorStatus(c, http.StatusNotFound, common.NewMessage(ProjectImageNotFoundMessage))
		return
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, service.ProjectImageMaxBytes+1))
	if err != nil || int64(len(data)) > service.ProjectImageMaxBytes {
		common.ApiErrorStatus(c, http.StatusNotFound, common.NewMessage(ProjectImageNotFoundMessage))
		return
	}
	contentType, _, width, height, err := validateProjectImage(data)
	if err != nil ||
		width > service.ProjectImageMaxDimension ||
		height > service.ProjectImageMaxDimension ||
		int64(width)*int64(height) > service.ProjectImageMaxPixels {
		common.ApiErrorStatus(c, http.StatusNotFound, common.NewMessage(ProjectImageNotFoundMessage))
		return
	}

	c.Header("Cache-Control", "private, max-age=31536000, immutable")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, contentType, data)
}

func writeProjectImageStorageError(c *gin.Context, err error) {
	common.SysError(common.LogText("project image storage failure: %s", err.Error()))
	common.ApiErrorStatus(c, http.StatusInternalServerError, common.NewMessage(ProjectImageStorageUnavailableMessage))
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

func validateProjectImage(data []byte) (string, string, int, int, error) {
	if len(data) == 0 {
		return "", "", 0, 0, io.ErrUnexpectedEOF
	}
	contentType := http.DetectContentType(data)
	switch contentType {
	case "image/jpeg":
		config, err := jpeg.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return "", "", 0, 0, err
		}
		return contentType, ".jpg", config.Width, config.Height, nil
	case "image/png":
		config, err := png.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return "", "", 0, 0, err
		}
		if isAnimatedPNG(data) {
			return "", "", 0, 0, errUnsupportedProjectImage
		}
		return contentType, ".png", config.Width, config.Height, nil
	case "image/webp":
		config, err := webp.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return "", "", 0, 0, err
		}
		if isAnimatedWebP(data) {
			return "", "", 0, 0, errUnsupportedProjectImage
		}
		return contentType, ".webp", config.Width, config.Height, nil
	default:
		return "", "", 0, 0, errUnsupportedProjectImage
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

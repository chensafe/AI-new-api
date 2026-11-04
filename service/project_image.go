package service

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	ProjectImageMaxBytes       int64 = 5 << 20
	ProjectImageMaxUploadBytes int64 = ProjectImageMaxBytes + (1 << 20)
	ProjectImageMaxDimension         = 8192
	ProjectImageMaxPixels      int64 = 40_000_000
	projectImageURLPrefix            = "/api/project-images/"
)

var (
	ErrProjectImageInvalidFilename  = errors.New("invalid project image filename")
	ErrProjectImageUntrustedDir     = errors.New("project image directory is not trusted")
	ErrProjectImageFileTooLarge     = errors.New("project image file is too large")
	projectImageFilenamePattern     = regexp.MustCompile(`^[0-9a-f]{32}\.(jpg|png|webp)$`)
	projectImageSupportedExtensions = map[string]struct{}{
		".jpg":  {},
		".png":  {},
		".webp": {},
	}
)

func IsProjectImageFilename(filename string) bool {
	if filename == "" || filename == "." || filename == ".." {
		return false
	}
	if filepath.Base(filename) != filename || path.Base(filename) != filename {
		return false
	}
	return projectImageFilenamePattern.MatchString(filename)
}

func ProjectImageURL(filename string) string {
	return projectImageURLPrefix + filename
}

func ProjectImageFilenameFromURL(value string) (string, bool) {
	parsed, err := url.Parse(strings.TrimSpace(value))
	if err != nil || parsed.Scheme != "" || parsed.Host != "" || parsed.User != nil || parsed.Fragment != "" {
		return "", false
	}
	filename, found := strings.CutPrefix(parsed.Path, projectImageURLPrefix)
	if !found || !IsProjectImageFilename(filename) {
		return "", false
	}
	return filename, true
}

func StoreProjectImageFile(data []byte, extension string) (string, error) {
	if _, ok := projectImageSupportedExtensions[extension]; !ok {
		return "", ErrProjectImageInvalidFilename
	}
	directory, err := trustedProjectImageDirectory(true)
	if err != nil {
		return "", err
	}
	for range 5 {
		filename, err := randomProjectImageFilename(extension)
		if err != nil {
			return "", err
		}
		imagePath := filepath.Join(directory, filename)
		file, err := os.OpenFile(imagePath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o640)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		// Uploads are treated as cache-like assets: no fsync is issued because
		// metadata plus the periodic orphan reconciliation recover interrupted writes.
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
	return "", fs.ErrExist
}

func OpenProjectImageFile(filename string) (*os.File, os.FileInfo, error) {
	if !IsProjectImageFilename(filename) {
		return nil, nil, ErrProjectImageInvalidFilename
	}
	directory, err := trustedProjectImageDirectory(false)
	if err != nil {
		return nil, nil, err
	}
	imagePath := filepath.Join(directory, filename)
	pathInfo, err := os.Lstat(imagePath)
	if err != nil {
		return nil, nil, err
	}
	if !pathInfo.Mode().IsRegular() {
		return nil, nil, fs.ErrNotExist
	}

	file, err := os.Open(imagePath)
	if err != nil {
		return nil, nil, err
	}
	fileInfo, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return nil, nil, err
	}
	if !fileInfo.Mode().IsRegular() || !os.SameFile(pathInfo, fileInfo) {
		_ = file.Close()
		return nil, nil, fs.ErrNotExist
	}
	if fileInfo.Size() > ProjectImageMaxBytes {
		_ = file.Close()
		return nil, nil, ErrProjectImageFileTooLarge
	}
	return file, fileInfo, nil
}

func DeleteProjectImageFile(filename string) error {
	if !IsProjectImageFilename(filename) {
		return ErrProjectImageInvalidFilename
	}
	directory, err := trustedProjectImageDirectory(false)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	err = os.Remove(filepath.Join(directory, filename))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

func projectImageDirectory() (string, error) {
	directory := strings.TrimSpace(os.Getenv("PROJECT_IMAGE_DIR"))
	if directory == "" {
		directory = filepath.Join("data", "project-images")
	}
	return filepath.Abs(directory)
}

func trustedProjectImageDirectory(create bool) (string, error) {
	directory, err := projectImageDirectory()
	if err != nil {
		return "", err
	}
	if create {
		if err := createProjectImageDirectory(directory); err != nil {
			return "", err
		}
	}
	if err := validateProjectImageDirectoryPath(directory); err != nil {
		return "", err
	}
	info, err := os.Lstat(directory)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", ErrProjectImageUntrustedDir
	}
	return directory, nil
}

func createProjectImageDirectory(directory string) error {
	existing := directory
	for {
		_, err := os.Lstat(existing)
		if err == nil {
			if err := validateProjectImageDirectoryPath(existing); err != nil {
				return err
			}
			break
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		parent := filepath.Dir(existing)
		if parent == existing {
			return err
		}
		existing = parent
	}
	if err := os.MkdirAll(directory, 0o750); err != nil {
		return err
	}
	return nil
}

func validateProjectImageDirectoryPath(directory string) error {
	clean := filepath.Clean(directory)
	if !filepath.IsAbs(clean) {
		return ErrProjectImageUntrustedDir
	}
	volume := filepath.VolumeName(clean)
	root := string(filepath.Separator)
	if volume != "" {
		root = volume + string(filepath.Separator)
	}
	remainder, found := strings.CutPrefix(clean, root)
	if !found {
		return ErrProjectImageUntrustedDir
	}
	current := root
	for component := range strings.SplitSeq(remainder, string(filepath.Separator)) {
		if component == "" {
			continue
		}
		current = filepath.Join(current, component)
		info, err := os.Lstat(current)
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			return ErrProjectImageUntrustedDir
		}
	}
	return nil
}

func randomProjectImageFilename(extension string) (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(value[:]) + extension, nil
}

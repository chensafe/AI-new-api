package controller

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

var projectInteractionViewerSequence atomic.Uint64

func projectImageTestPNG(t *testing.T) []byte {
	t.Helper()
	var body bytes.Buffer
	source := image.NewRGBA(image.Rect(0, 0, 2, 2))
	source.Set(0, 0, color.RGBA{R: 255, A: 255})
	require.NoError(t, png.Encode(&body, source))
	return body.Bytes()
}

func projectImageTestJPEG(t *testing.T) []byte {
	t.Helper()
	var body bytes.Buffer
	source := image.NewRGBA(image.Rect(0, 0, 2, 2))
	source.Set(0, 0, color.RGBA{G: 255, A: 255})
	require.NoError(t, jpeg.Encode(&body, source, nil))
	return body.Bytes()
}

func projectImageTestWebP(t *testing.T) []byte {
	t.Helper()
	data, err := base64.StdEncoding.DecodeString("UklGRiIAAABXRUJQVlA4IBYAAAAwAQCdASoBAAEADsD+JaQAA3AAAAAA")
	require.NoError(t, err)
	return data
}

func projectImageTestAnimatedPNG(t *testing.T) []byte {
	t.Helper()
	data := projectImageTestPNG(t)
	chunkData := make([]byte, 8)
	binary.BigEndian.PutUint32(chunkData[:4], 2)
	chunkTypeAndData := append([]byte("acTL"), chunkData...)
	chunk := make([]byte, 12+len(chunkData))
	binary.BigEndian.PutUint32(chunk[:4], uint32(len(chunkData)))
	copy(chunk[4:8], "acTL")
	copy(chunk[8:16], chunkData)
	binary.BigEndian.PutUint32(chunk[16:], crc32.ChecksumIEEE(chunkTypeAndData))
	insertAt := 8 + 12 + 13
	return append(append(append([]byte{}, data[:insertAt]...), chunk...), data[insertAt:]...)
}

func projectImageTestAnimatedWebP(t *testing.T) []byte {
	t.Helper()
	data, err := base64.StdEncoding.DecodeString("UklGRjYBAABXRUJQVlA4WAoAAAACAAAABwAABwAAQU5JTQYAAAD/////AABBTk1GnAAAAAAAAAAAAAcAAAcAAPQBAAJWUDgghAAAAJACAJ0BKggACAACADQlsAJ0MoA6QApUpcrXQxZgAP7xvH4Mzb5PUl9i8SYs9LsFD/mLNfTXj+3K+k/E8uCJ8vCnQEvw9SdXs9lPAjJ3odwBPlSj/8dnY7CkJkH77/lRVtH//KBw/5UP9ORJax/E7974hFQGF5P97z3xQ9bdz/mhn0gAAEFOTUZmAAAAAAAAAwAABwAAAQAA9AEAAFZQOCBOAAAAtAIAnQEqCAACAAAANCWoAnRHAH8AygD9AAUqbGagAP7nSYH9b/tXyV8HYjP/+PlcTv+O9//x8rid4aP/+i118n//gN1//sWuvk/9FgAA")
	require.NoError(t, err)
	return data
}

func projectImageTestPNGWithDimensions(t *testing.T, width, height uint32) []byte {
	t.Helper()
	ihdr := make([]byte, 13)
	binary.BigEndian.PutUint32(ihdr[:4], width)
	binary.BigEndian.PutUint32(ihdr[4:8], height)
	ihdr[8] = 8
	ihdr[9] = 6
	chunkData := append([]byte("IHDR"), ihdr...)
	chunk := make([]byte, 12+len(ihdr))
	binary.BigEndian.PutUint32(chunk[:4], uint32(len(ihdr)))
	copy(chunk[4:8], "IHDR")
	copy(chunk[8:21], ihdr)
	binary.BigEndian.PutUint32(chunk[21:], crc32.ChecksumIEEE(chunkData))
	iend := []byte{0, 0, 0, 0, 'I', 'E', 'N', 'D', 0xae, 0x42, 0x60, 0x82}
	return append(append([]byte("\x89PNG\r\n\x1a\n"), chunk...), iend...)
}

func projectImageMultipartRequest(
	t *testing.T,
	files []struct {
		filename string
		data     []byte
	},
) (*httptest.ResponseRecorder, *http.Request) {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for _, file := range files {
		part, err := writer.CreateFormFile(projectImageUploadFieldName, file.filename)
		require.NoError(t, err)
		_, err = part.Write(file.data)
		require.NoError(t, err)
	}
	require.NoError(t, writer.Close())

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/projects/images", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	return recorder, request
}

func callProjectImageUpload(t *testing.T, filename string, data []byte) *httptest.ResponseRecorder {
	t.Helper()
	recorder, request := projectImageMultipartRequest(t, []struct {
		filename string
		data     []byte
	}{{filename: filename, data: data}})
	context, _ := gin.CreateTestContext(recorder)
	context.Request = request
	context.Set("id", 42)
	UploadProjectImage(context)
	return recorder
}

func callProjectImageGet(filename string) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Params = gin.Params{{Key: "filename", Value: filename}}
	context.Request = httptest.NewRequest(http.MethodGet, "/api/project-images/"+filename, nil)
	GetProjectImage(context)
	return recorder
}

func uniqueProjectInteractionViewer(t *testing.T) (int, string) {
	t.Helper()
	sequence := projectInteractionViewerSequence.Add(1)
	return 900000000 + int(sequence), fmt.Sprintf("[2001:db8::%x]:1234", sequence)
}

func callPublicProjectHandler(t *testing.T, handler gin.HandlerFunc, projectID, userID int) map[string]any {
	t.Helper()
	recorder := performPublicProjectHandler(handler, "/api/projects", projectID, userID)

	var response struct {
		Success bool           `json:"success"`
		Data    map[string]any `json:"data"`
	}
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response), recorder.Body.String())
	require.True(t, response.Success, recorder.Body.String())
	return response.Data
}

func performPublicProjectHandler(handler gin.HandlerFunc, path string, projectID, userID int) *httptest.ResponseRecorder {
	return performPublicProjectHandlerWithRole(handler, path, projectID, userID, 0)
}

func performPublicProjectHandlerWithRole(handler gin.HandlerFunc, path string, projectID, userID, role int) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	if projectID > 0 {
		context.Params = gin.Params{{Key: "id", Value: strconv.Itoa(projectID)}}
	}
	context.Request = httptest.NewRequest(http.MethodGet, path, nil)
	if userID > 0 {
		context.Set("id", userID)
		context.Set("role", role)
	}
	handler(context)
	return recorder
}

func TestProjectVisibilityContactRequiresAuthenticatedUser(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := useProjectCategoryTestDB(t, "sqlite", "")
	require.NoError(t, db.AutoMigrate(&model.ProjectLike{}, &model.ProjectMember{}, &model.ProjectImage{}))

	owner := model.User{
		Username:    "2401170103",
		Password:    "unused",
		DisplayName: "Project Owner",
		StudentId:   "2401170103",
		Email:       "owner@example.com",
		AffCode:     "public-project-owner",
	}
	require.NoError(t, db.Create(&owner).Error)
	category := model.ProjectCategory{Name: "Developer Tools", Enabled: true}
	require.NoError(t, db.Create(&category).Error)
	project := model.Project{
		OwnerId:           owner.Id,
		CategoryId:        category.Id,
		Title:             "Public Project",
		Summary:           "Public summary",
		Description:       "Public description",
		ContactUrl:        "https://example.com/contact",
		TechStack:         "Go",
		Tags:              "tools",
		PublicationStatus: model.ProjectPublicationStatusPublished,
		DevelopmentStatus: model.ProjectDevelopmentStatusMaintained,
	}
	require.NoError(t, db.Create(&project).Error)
	require.NoError(t, db.Create(&model.ProjectMember{
		ProjectId: project.Id,
		UserId:    owner.Id,
		Name:      owner.DisplayName,
		StudentId: owner.StudentId,
		Role:      "Maintainer",
	}).Error)

	anonymous := callPublicProjectHandler(t, GetPublishedProject, project.Id, 0)
	assert.NotContains(t, anonymous, "contact_url")
	assertOwnerAndMemberFieldsAreSafe(t, anonymous)

	authenticated := callPublicProjectHandler(t, GetPublishedProject, project.Id, owner.Id)
	assert.Equal(t, "https://example.com/contact", authenticated["contact_url"])
	assert.Equal(t, "Public description", authenticated["description"])
	assertOwnerAndMemberFieldsAreSafe(t, authenticated)
}

func TestProjectDraftDetailVisibilityAndViewCounting(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := useProjectMutationTestDB(t)
	owner := model.User{Username: "draft-owner", Password: "unused", DisplayName: "Draft Owner", AffCode: "draft-owner-aff"}
	admin := model.User{Username: "draft-admin", Password: "unused", Role: common.RoleAdminUser, AffCode: "draft-admin-aff"}
	outsider := model.User{Username: "draft-outsider", Password: "unused", AffCode: "draft-outsider-aff"}
	require.NoError(t, db.Create(&owner).Error)
	require.NoError(t, db.Create(&admin).Error)
	require.NoError(t, db.Create(&outsider).Error)
	category := model.ProjectCategory{Name: "Draft Visibility", Enabled: true}
	require.NoError(t, db.Create(&category).Error)
	project := model.Project{
		OwnerId: owner.Id, CategoryId: category.Id, Title: "Draft project",
		Summary: "Draft summary", Description: "Draft description",
		ContactUrl:        "https://example.com/contact",
		PublicationStatus: model.ProjectPublicationStatusDraft,
		DevelopmentStatus: model.ProjectDevelopmentStatusDeveloping,
	}
	require.NoError(t, db.Create(&project).Error)

	decode := func(recorder *httptest.ResponseRecorder) map[string]any {
		var response map[string]any
		require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response), recorder.Body.String())
		return response
	}

	anonymous := decode(performPublicProjectHandler(GetPublishedProject, "/api/projects/1", project.Id, 0))
	assert.Equal(t, false, anonymous["success"])
	assert.Equal(t, ProjectNotFoundMessage, anonymous["message_key"])
	outsiderResponse := decode(performPublicProjectHandler(GetPublishedProject, "/api/projects/1", project.Id, outsider.Id))
	assert.Equal(t, false, outsiderResponse["success"])

	ownerResponse := decode(performPublicProjectHandler(GetPublishedProject, "/api/projects/1", project.Id, owner.Id))
	require.Equal(t, true, ownerResponse["success"])
	data, ok := ownerResponse["data"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "https://example.com/contact", data["contact_url"])
	assert.Equal(t, float64(0), data["view_count"])

	adminResponse := decode(performPublicProjectHandlerWithRole(GetPublishedProject, "/api/projects/1", project.Id, admin.Id, common.RoleAdminUser))
	assert.Equal(t, true, adminResponse["success"])

	var stored model.Project
	require.NoError(t, db.First(&stored, project.Id).Error)
	assert.Zero(t, stored.ViewCount)
}

func TestProjectInteractionControllerLikeStateFailureIsNonFatal(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := useProjectMutationTestDB(t)
	owner := model.User{Username: "like-state-failure-owner", Password: "unused", AffCode: "like-state-failure-owner-aff"}
	require.NoError(t, db.Create(&owner).Error)
	category := model.ProjectCategory{Name: "Like State Failure", Enabled: true}
	require.NoError(t, db.Create(&category).Error)
	project := model.Project{
		OwnerId:           owner.Id,
		CategoryId:        category.Id,
		Title:             "Like State Failure Project",
		Summary:           "Like state summary",
		Description:       "Like state description",
		PublicationStatus: model.ProjectPublicationStatusPublished,
		DevelopmentStatus: model.ProjectDevelopmentStatusMaintained,
		ViewCount:         11,
	}
	require.NoError(t, db.Create(&project).Error)

	var calls []string
	previousLookup := projectLikedByUser
	projectLikedByUser = func(int, int) (bool, error) {
		calls = append(calls, "like")
		return false, errors.New("forced like-state failure")
	}
	t.Cleanup(func() {
		projectLikedByUser = previousLookup
	})
	previousRecorder := recordProjectView
	recordProjectView = func(projectID int, viewerKey string) (service.ProjectViewResult, error) {
		calls = append(calls, "view")
		return previousRecorder(projectID, viewerKey)
	}
	t.Cleanup(func() {
		recordProjectView = previousRecorder
	})
	var logOutput bytes.Buffer
	previousErrorWriter := gin.DefaultErrorWriter
	gin.DefaultErrorWriter = &logOutput
	t.Cleanup(func() {
		gin.DefaultErrorWriter = previousErrorWriter
	})

	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Params = gin.Params{{Key: "id", Value: strconv.Itoa(project.Id)}}
	context.Request = httptest.NewRequest(http.MethodGet, "/api/projects/"+strconv.Itoa(project.Id), nil)
	viewerID, remoteAddr := uniqueProjectInteractionViewer(t)
	context.Request.RemoteAddr = remoteAddr
	context.Set("id", viewerID)
	GetPublishedProject(context)

	var response struct {
		Success bool           `json:"success"`
		Data    map[string]any `json:"data"`
	}
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response), recorder.Body.String())
	require.True(t, response.Success, recorder.Body.String())
	assert.Equal(t, "Like State Failure Project", response.Data["title"])
	assert.NotContains(t, response.Data, "liked_by_me")
	assert.Equal(t, float64(12), response.Data["view_count"])
	assert.Equal(t, []string{"like", "view"}, calls)
	assert.Contains(t, logOutput.String(), "failed to read project like state")
	assert.Contains(t, logOutput.String(), "project_id")
	assert.NotContains(t, logOutput.String(), strconv.Itoa(viewerID))
	assert.NotContains(t, logOutput.String(), remoteAddr)

	var stored model.Project
	require.NoError(t, db.First(&stored, project.Id).Error)
	assert.Equal(t, int64(12), stored.ViewCount)
}

func TestProjectInteractionControllerLikedByMe(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := useProjectMutationTestDB(t)
	owner := model.User{Username: "liked-by-me-owner", Password: "unused", AffCode: "liked-by-me-owner-aff"}
	require.NoError(t, db.Create(&owner).Error)
	category := model.ProjectCategory{Name: "Liked By Me", Enabled: true}
	require.NoError(t, db.Create(&category).Error)
	project := model.Project{
		OwnerId:           owner.Id,
		CategoryId:        category.Id,
		Title:             "Liked By Me Project",
		Summary:           "Liked summary",
		Description:       "Liked description",
		PublicationStatus: model.ProjectPublicationStatusPublished,
		DevelopmentStatus: model.ProjectDevelopmentStatusMaintained,
	}
	require.NoError(t, db.Create(&project).Error)

	anonymous := callPublicProjectHandler(t, GetPublishedProject, project.Id, 0)
	assert.NotContains(t, anonymous, "liked_by_me")

	notLiked := callPublicProjectHandler(t, GetPublishedProject, project.Id, owner.Id)
	assert.Equal(t, false, notLiked["liked_by_me"])

	require.NoError(t, db.Create(&model.ProjectLike{ProjectId: project.Id, UserId: owner.Id}).Error)
	liked := callPublicProjectHandler(t, GetPublishedProject, project.Id, owner.Id)
	assert.Equal(t, true, liked["liked_by_me"])
}

func TestProjectInteractionControllerLikeLifecycle(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := useProjectMutationTestDB(t)
	owner := model.User{Username: "interaction-owner", Password: "unused", AffCode: "interaction-owner-aff"}
	require.NoError(t, db.Create(&owner).Error)
	category := model.ProjectCategory{Name: "Interaction", Enabled: true}
	require.NoError(t, db.Create(&category).Error)
	project := model.Project{
		OwnerId:           owner.Id,
		CategoryId:        category.Id,
		Title:             "Interaction Project",
		Summary:           "Interaction summary",
		Description:       "Interaction description",
		PublicationStatus: model.ProjectPublicationStatusPublished,
		DevelopmentStatus: model.ProjectDevelopmentStatusMaintained,
	}
	require.NoError(t, db.Create(&project).Error)

	decodeLike := func(recorder *httptest.ResponseRecorder) struct {
		Success bool `json:"success"`
		Data    struct {
			Liked     bool  `json:"liked"`
			LikeCount int64 `json:"like_count"`
		} `json:"data"`
	} {
		t.Helper()
		var response struct {
			Success bool `json:"success"`
			Data    struct {
				Liked     bool  `json:"liked"`
				LikeCount int64 `json:"like_count"`
			} `json:"data"`
		}
		require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response), recorder.Body.String())
		return response
	}

	for i := range 2 {
		recorder := callProjectMutationHandler(
			t,
			LikeProject,
			http.MethodPost,
			"/api/projects/"+strconv.Itoa(project.Id)+"/like",
			nil,
			project.Id,
			owner.Id,
			common.RoleCommonUser,
		)
		response := decodeLike(recorder)
		require.True(t, response.Success, recorder.Body.String())
		assert.True(t, response.Data.Liked)
		assert.Equal(t, int64(1), response.Data.LikeCount, "request %d", i+1)
	}

	unliked := callProjectMutationHandler(
		t,
		UnlikeProject,
		http.MethodDelete,
		"/api/projects/"+strconv.Itoa(project.Id)+"/like",
		nil,
		project.Id,
		owner.Id,
		common.RoleCommonUser,
	)
	response := decodeLike(unliked)
	require.True(t, response.Success, unliked.Body.String())
	assert.False(t, response.Data.Liked)
	assert.Zero(t, response.Data.LikeCount)
}

func TestProjectInteractionControllerServesDetailWhenAnalyticsFail(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := useProjectMutationTestDB(t)
	owner := model.User{Username: "analytics-failure-owner", Password: "unused", AffCode: "analytics-failure-owner-aff"}
	require.NoError(t, db.Create(&owner).Error)
	category := model.ProjectCategory{Name: "Analytics Failure", Enabled: true}
	require.NoError(t, db.Create(&category).Error)
	project := model.Project{
		OwnerId:           owner.Id,
		CategoryId:        category.Id,
		Title:             "Analytics Failure Project",
		Summary:           "Analytics summary",
		Description:       "Analytics description",
		PublicationStatus: model.ProjectPublicationStatusPublished,
		DevelopmentStatus: model.ProjectDevelopmentStatusMaintained,
		ViewCount:         7,
	}
	require.NoError(t, db.Create(&project).Error)

	previousRecorder := recordProjectView
	recordProjectView = func(int, string) (service.ProjectViewResult, error) {
		return service.ProjectViewResult{}, errors.New("forced analytics failure")
	}
	t.Cleanup(func() {
		recordProjectView = previousRecorder
	})
	var logOutput bytes.Buffer
	previousErrorWriter := gin.DefaultErrorWriter
	gin.DefaultErrorWriter = &logOutput
	t.Cleanup(func() {
		gin.DefaultErrorWriter = previousErrorWriter
	})

	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Params = gin.Params{{Key: "id", Value: strconv.Itoa(project.Id)}}
	context.Request = httptest.NewRequest(http.MethodGet, "/api/projects/"+strconv.Itoa(project.Id), nil)
	context.Request.RemoteAddr = "198.51.100.44:1234"
	GetPublishedProject(context)

	var response struct {
		Success bool           `json:"success"`
		Data    map[string]any `json:"data"`
	}
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response), recorder.Body.String())
	require.True(t, response.Success, recorder.Body.String())
	assert.Equal(t, "Analytics Failure Project", response.Data["title"])
	assert.Equal(t, float64(7), response.Data["view_count"])
	assert.Contains(t, logOutput.String(), "failed to record project view")
	assert.Contains(t, logOutput.String(), "project_id")
	assert.NotContains(t, logOutput.String(), "198.51.100.44")
}

func TestProjectInteractionControllerCountsValidPublishedViews(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := useProjectMutationTestDB(t)
	owner := model.User{Username: "view-owner", Password: "unused", AffCode: "view-owner-aff"}
	require.NoError(t, db.Create(&owner).Error)
	category := model.ProjectCategory{Name: "Views", Enabled: true}
	require.NoError(t, db.Create(&category).Error)
	published := model.Project{
		OwnerId:           owner.Id,
		CategoryId:        category.Id,
		Title:             "Viewed Project",
		Summary:           "Viewed summary",
		Description:       "Viewed description",
		PublicationStatus: model.ProjectPublicationStatusPublished,
		DevelopmentStatus: model.ProjectDevelopmentStatusMaintained,
	}
	require.NoError(t, db.Create(&published).Error)
	draft := model.Project{
		OwnerId:           owner.Id,
		CategoryId:        category.Id,
		Title:             "Draft Project",
		Summary:           "Draft summary",
		Description:       "Draft description",
		PublicationStatus: model.ProjectPublicationStatusDraft,
		DevelopmentStatus: model.ProjectDevelopmentStatusDeveloping,
	}
	require.NoError(t, db.Create(&draft).Error)

	requestView := func(projectID, userID int, remoteAddr string) map[string]any {
		t.Helper()
		recorder := httptest.NewRecorder()
		context, _ := gin.CreateTestContext(recorder)
		context.Params = gin.Params{{Key: "id", Value: strconv.Itoa(projectID)}}
		context.Request = httptest.NewRequest(http.MethodGet, "/api/projects/"+strconv.Itoa(projectID), nil)
		context.Request.RemoteAddr = remoteAddr
		if userID > 0 {
			context.Set("id", userID)
		}
		GetPublishedProject(context)

		var response struct {
			Success bool           `json:"success"`
			Data    map[string]any `json:"data"`
		}
		require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response), recorder.Body.String())
		require.True(t, response.Success, recorder.Body.String())
		return response.Data
	}

	_, firstIP := uniqueProjectInteractionViewer(t)
	_, secondIP := uniqueProjectInteractionViewer(t)
	authenticatedID, authenticatedIP := uniqueProjectInteractionViewer(t)
	_, authenticatedSecondIP := uniqueProjectInteractionViewer(t)

	first := requestView(published.Id, 0, firstIP)
	assert.Equal(t, float64(1), first["view_count"])
	duplicate := requestView(published.Id, 0, firstIP)
	assert.Equal(t, float64(1), duplicate["view_count"])
	otherIP := requestView(published.Id, 0, secondIP)
	assert.Equal(t, float64(2), otherIP["view_count"])
	authenticated := requestView(published.Id, authenticatedID, authenticatedIP)
	assert.Equal(t, float64(3), authenticated["view_count"])
	authenticatedAgain := requestView(published.Id, authenticatedID, authenticatedSecondIP)
	assert.Equal(t, float64(3), authenticatedAgain["view_count"])

	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Params = gin.Params{{Key: "id", Value: strconv.Itoa(draft.Id)}}
	context.Request = httptest.NewRequest(http.MethodGet, "/api/projects/"+strconv.Itoa(draft.Id), nil)
	context.Request.RemoteAddr = "198.51.100.35:1234"
	GetPublishedProject(context)
	var response struct {
		Success bool `json:"success"`
	}
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response), recorder.Body.String())
	assert.False(t, response.Success)

	var stored model.Project
	require.NoError(t, db.First(&stored, draft.Id).Error)
	assert.Zero(t, stored.ViewCount)
}

func TestProjectPublicListUsesCardDTO(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := useProjectCategoryTestDB(t, "sqlite", "")
	require.NoError(t, db.AutoMigrate(&model.ProjectMember{}, &model.ProjectImage{}))

	owner := model.User{
		Username:    "2401170103",
		Password:    "unused",
		DisplayName: "Project Owner",
		StudentId:   "2401170103",
		Email:       "owner@example.com",
		AffCode:     "card-project-owner",
	}
	require.NoError(t, db.Create(&owner).Error)
	category := model.ProjectCategory{Name: "Developer Tools", Description: "Tools", Enabled: true}
	require.NoError(t, db.Create(&category).Error)
	project := model.Project{
		OwnerId:           owner.Id,
		CategoryId:        category.Id,
		Title:             "Card Project",
		Summary:           "Card summary",
		Description:       "Detail-only markdown",
		CoverImageUrl:     "https://example.com/cover.png",
		RepositoryUrl:     "https://example.com/repo",
		DemoUrl:           "https://example.com/demo",
		DocsUrl:           "https://example.com/docs",
		ContactUrl:        "https://example.com/contact",
		TechStack:         "Go, React",
		Tags:              "tools, ai",
		RecruitingRoles:   "Backend maintainer",
		PublicationStatus: model.ProjectPublicationStatusPublished,
		DevelopmentStatus: model.ProjectDevelopmentStatusRecruiting,
		LikeCount:         12,
		ViewCount:         34,
	}
	require.NoError(t, db.Create(&project).Error)
	for i := 1; i <= 4; i++ {
		require.NoError(t, db.Create(&model.ProjectMember{
			ProjectId:  project.Id,
			UserId:     owner.Id,
			Name:       "Member " + strconv.Itoa(i),
			StudentId:  "student-" + strconv.Itoa(i),
			Role:       "Role " + strconv.Itoa(i),
			AvatarUrl:  "https://example.com/avatar-" + strconv.Itoa(i) + ".png",
			ProfileUrl: "https://example.com/profile-" + strconv.Itoa(i),
			SortOrder:  i,
		}).Error)
	}
	require.NoError(t, db.Create(&model.ProjectImage{
		ProjectId: project.Id,
		Url:       "https://example.com/screenshot.png",
		SortOrder: 1,
	}).Error)

	recorder := performPublicProjectHandler(ListPublishedProjects, "/api/projects", 0, owner.Id)
	var response struct {
		Success bool `json:"success"`
		Data    struct {
			Items []map[string]any `json:"items"`
		} `json:"data"`
	}
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response), recorder.Body.String())
	require.True(t, response.Success, recorder.Body.String())
	require.Len(t, response.Data.Items, 1)
	item := response.Data.Items[0]
	for _, field := range []string{"description", "repository_url", "demo_url", "docs_url", "contact_url", "recruiting_roles", "owner", "images"} {
		assert.NotContains(t, item, field)
	}
	for _, field := range []string{"id", "title", "summary", "cover_image_url", "tech_stack", "tags", "publication_status", "development_status", "like_count", "view_count", "created_at", "updated_at", "category", "members"} {
		assert.Contains(t, item, field)
	}

	categoryDTO, ok := item["category"].(map[string]any)
	require.True(t, ok)
	assert.Len(t, categoryDTO, 4)
	assert.Equal(t, []string{"description", "id", "name", "sort_order"}, sortedMapKeys(categoryDTO))

	members, ok := item["members"].([]any)
	require.True(t, ok)
	require.Len(t, members, 3)
	for _, rawMember := range members {
		member, ok := rawMember.(map[string]any)
		require.True(t, ok)
		assert.Equal(t, []string{"avatar_url", "id", "name", "sort_order"}, sortedMapKeys(member))
	}
}

func sortedMapKeys(values map[string]any) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

func assertOwnerAndMemberFieldsAreSafe(t *testing.T, project map[string]any) {
	t.Helper()
	owner, ok := project["owner"].(map[string]any)
	require.True(t, ok)
	for _, forbidden := range []string{"password", "student_id", "email", "username", "access_token"} {
		assert.NotContains(t, owner, forbidden)
	}
	members, ok := project["members"].([]any)
	require.True(t, ok)
	require.NotEmpty(t, members)
	member, ok := members[0].(map[string]any)
	require.True(t, ok)
	for _, forbidden := range []string{"student_id", "user_id"} {
		assert.NotContains(t, member, forbidden)
	}
	category, ok := project["category"].(map[string]any)
	require.True(t, ok)
	assert.NotContains(t, category, "name_key")
}

func TestProjectPublicCategoriesOnlyReturnsEnabled(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := useProjectCategoryTestDB(t, "sqlite", "")
	require.NoError(t, db.Create(&[]model.ProjectCategory{
		{Name: "First", SortOrder: 2, Enabled: true},
		{Name: "Hidden", SortOrder: 1, Enabled: false},
		{Name: "Second", SortOrder: 1, Enabled: true},
	}).Error)

	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(http.MethodGet, "/api/project-categories", nil)
	ListEnabledProjectCategories(context)

	var response struct {
		Success bool             `json:"success"`
		Data    []map[string]any `json:"data"`
	}
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response), recorder.Body.String())
	require.True(t, response.Success, recorder.Body.String())
	require.Len(t, response.Data, 2)
	assert.Equal(t, "Second", response.Data[0]["name"])
	assert.Equal(t, "First", response.Data[1]["name"])
	for _, category := range response.Data {
		assert.Equal(t, []string{"description", "id", "name", "sort_order"}, sortedMapKeys(category))
	}
}

func TestProjectPublicListRejectsInvalidCategoryID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	useProjectCategoryTestDB(t, "sqlite", "")

	for _, query := range []string{"category_id=abc", "category_id=0", "category_id=-1", "category_id="} {
		t.Run(query, func(t *testing.T) {
			recorder := performPublicProjectHandler(ListPublishedProjects, "/api/projects?"+query, 0, 0)
			assert.Equal(t, http.StatusBadRequest, recorder.Code)
			var response struct {
				Success    bool   `json:"success"`
				MessageKey string `json:"message_key"`
			}
			require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response), recorder.Body.String())
			assert.False(t, response.Success)
			assert.Equal(t, ProjectInvalidCategoryIDMessage, response.MessageKey)
		})
	}
}

type projectMutationTestResponse struct {
	Success    bool                 `json:"success"`
	Message    string               `json:"message"`
	MessageKey string               `json:"message_key"`
	Data       ownedProjectResponse `json:"data"`
}

func useProjectMutationTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db := useProjectCategoryTestDB(t, "sqlite", "")
	previousLogDB := model.LOG_DB
	previousRedis := common.RedisEnabled
	model.LOG_DB = db
	common.RedisEnabled = false
	t.Cleanup(func() {
		model.LOG_DB = previousLogDB
		common.RedisEnabled = previousRedis
	})
	require.NoError(t, db.AutoMigrate(&model.ProjectMember{}, &model.ProjectImage{}, &model.ProjectImageUpload{}, &model.ProjectLike{}, &model.AuditLog{}))
	return db
}

func callProjectMutationHandler(t *testing.T, handler gin.HandlerFunc, method, path string, body any, projectID, userID, role int) *httptest.ResponseRecorder {
	t.Helper()
	var encoded []byte
	var err error
	if body != nil {
		encoded, err = common.Marshal(body)
		require.NoError(t, err)
	}
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(method, path, bytes.NewReader(encoded))
	context.Set("id", userID)
	context.Set("role", role)
	if projectID > 0 {
		context.Params = gin.Params{{Key: "id", Value: strconv.Itoa(projectID)}}
	}
	handler(context)
	return recorder
}

func validProjectMutationRequestBody(categoryID int) map[string]any {
	return map[string]any{
		"category_id":        categoryID,
		"title":              "Project Toolkit",
		"summary":            "A useful project toolkit",
		"description":        "## Overview\n\nProject details.",
		"contribution_guide": "## Contributing\n\nOpen a pull request.",
		"cover_image_url":    "/api/project-images/cover.png",
		"repository_url":     "https://example.com/repository",
		"demo_url":           "https://example.com/demo",
		"docs_url":           "https://example.com/docs",
		"contact_url":        "https://example.com/contact",
		"tech_stack":         []string{"Go", "React"},
		"tags":               []string{"developer-tools", "ai"},
		"recruiting_roles":   []string{"Backend maintainer"},
		"publication_status": model.ProjectPublicationStatusPublished,
		"development_status": model.ProjectDevelopmentStatusRecruiting,
		"members": []map[string]any{{
			"name":        "External Member",
			"student_id":  "external-1",
			"role":        "Maintainer",
			"avatar_url":  "/api/project-images/avatar.png",
			"profile_url": "https://example.com/profile",
			"sort_order":  1,
		}},
		"images": []map[string]any{{
			"url":        "/api/project-images/screenshot.png",
			"sort_order": 1,
		}},
	}
}

func decodeProjectMutationTestResponse(t *testing.T, recorder *httptest.ResponseRecorder) projectMutationTestResponse {
	t.Helper()
	var response projectMutationTestResponse
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response), recorder.Body.String())
	return response
}

func TestProjectCRUDControllerCreateAndUpdate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := useProjectMutationTestDB(t)
	owner := model.User{Username: "controller-owner", Password: "unused", DisplayName: "Controller Owner", AffCode: "controller-owner-aff"}
	require.NoError(t, db.Create(&owner).Error)
	category := model.ProjectCategory{Name: "Controller Tools", Enabled: true}
	require.NoError(t, db.Create(&category).Error)

	create := callProjectMutationHandler(
		t,
		CreateProject,
		http.MethodPost,
		"/api/projects",
		validProjectMutationRequestBody(category.Id),
		0,
		owner.Id,
		common.RoleCommonUser,
	)
	created := decodeProjectMutationTestResponse(t, create)
	require.True(t, created.Success, create.Body.String())
	require.NotZero(t, created.Data.Id)
	assert.Equal(t, "Project Toolkit", created.Data.Title)
	assert.Equal(t, "Go, React", created.Data.TechStack)
	assert.Equal(t, "## Contributing\n\nOpen a pull request.", created.Data.ContributionGuide)
	require.Len(t, created.Data.Members, 1)
	assert.Equal(t, "external-1", created.Data.Members[0].StudentId)
	require.Len(t, created.Data.Images, 1)

	updateBody := validProjectMutationRequestBody(category.Id)
	updateBody["title"] = "Controller Updated"
	updateBody["tech_stack"] = []string{"Rust", "React"}
	updateBody["publication_status"] = model.ProjectPublicationStatusUnlisted
	updateBody["members"] = []map[string]any{{"name": "Replacement Member", "role": "Maintainer"}}
	updateBody["images"] = []map[string]any{{"url": "/api/project-images/replacement.png"}}
	update := callProjectMutationHandler(
		t,
		UpdateProject,
		http.MethodPatch,
		"/api/projects/"+strconv.Itoa(created.Data.Id),
		updateBody,
		created.Data.Id,
		owner.Id,
		common.RoleCommonUser,
	)
	updated := decodeProjectMutationTestResponse(t, update)
	require.True(t, updated.Success, update.Body.String())
	assert.Equal(t, "Controller Updated", updated.Data.Title)
	assert.Equal(t, "Rust, React", updated.Data.TechStack)
	assert.Equal(t, model.ProjectPublicationStatusUnlisted, updated.Data.PublicationStatus)
	require.Len(t, updated.Data.Members, 1)
	assert.Equal(t, "Replacement Member", updated.Data.Members[0].Name)
	require.Len(t, updated.Data.Images, 1)
	assert.Equal(t, "/api/project-images/replacement.png", updated.Data.Images[0].Url)
}

func TestProjectMutationControllerRejectsInvalidURLs(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := useProjectMutationTestDB(t)
	owner := model.User{Username: "invalid-url-owner", Password: "unused", AffCode: "invalid-url-owner-aff"}
	require.NoError(t, db.Create(&owner).Error)
	category := model.ProjectCategory{Name: "Invalid URL", Enabled: true}
	require.NoError(t, db.Create(&category).Error)

	for _, field := range []string{"repository_url", "demo_url", "docs_url", "contact_url"} {
		t.Run(field, func(t *testing.T) {
			body := validProjectMutationRequestBody(category.Id)
			body[field] = "javascript:alert(1)"
			recorder := callProjectMutationHandler(
				t,
				CreateProject,
				http.MethodPost,
				"/api/projects",
				body,
				0,
				owner.Id,
				common.RoleCommonUser,
			)
			response := decodeProjectMutationTestResponse(t, recorder)
			assert.False(t, response.Success)
			assert.Equal(t, ProjectInvalidURLMessage, response.MessageKey)
		})
	}
}

func TestProjectMutationControllerLinkedMemberPrivacy(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := useProjectMutationTestDB(t)
	owner := model.User{
		Username:    "self-member-owner",
		Password:    "unused",
		DisplayName: "Canonical Owner",
		StudentId:   "24019999",
		Email:       "private@example.com",
		AffCode:     "self-member-owner-aff",
	}
	other := model.User{
		Username:    "other-linked-user",
		Password:    "unused",
		DisplayName: "Other Linked User",
		StudentId:   "24018888",
		AffCode:     "other-linked-user-aff",
	}
	require.NoError(t, db.Create(&owner).Error)
	require.NoError(t, db.Create(&other).Error)
	category := model.ProjectCategory{Name: "Member Privacy", Enabled: true}
	require.NoError(t, db.Create(&category).Error)

	arbitraryLink := validProjectMutationRequestBody(category.Id)
	arbitraryLink["members"] = []map[string]any{{
		"user_id": other.Id,
		"name":    other.DisplayName,
		"role":    "Maintainer",
	}}
	rejected := callProjectMutationHandler(
		t,
		CreateProject,
		http.MethodPost,
		"/api/projects",
		arbitraryLink,
		0,
		owner.Id,
		common.RoleCommonUser,
	)
	response := decodeProjectMutationTestResponse(t, rejected)
	require.True(t, response.Success, rejected.Body.String())
	require.Len(t, response.Data.Members, 1)
	assert.Zero(t, response.Data.Members[0].UserId)
	assert.Equal(t, other.DisplayName, response.Data.Members[0].Name)

	selfLink := validProjectMutationRequestBody(category.Id)
	selfLink["members"] = []map[string]any{{
		"user_id":    owner.Id,
		"name":       "Impersonated Name",
		"student_id": "impersonated-student",
		"role":       "Owner",
	}}
	created := callProjectMutationHandler(
		t,
		CreateProject,
		http.MethodPost,
		"/api/projects",
		selfLink,
		0,
		owner.Id,
		common.RoleCommonUser,
	)
	createdResponse := decodeProjectMutationTestResponse(t, created)
	require.True(t, createdResponse.Success, created.Body.String())
	require.Len(t, createdResponse.Data.Members, 1)
	assert.Equal(t, owner.DisplayName, createdResponse.Data.Members[0].Name)
	assert.Equal(t, owner.StudentId, createdResponse.Data.Members[0].StudentId)
	require.NotNil(t, createdResponse.Data.Owner)
	assert.Equal(t, owner.DisplayName, createdResponse.Data.Owner.DisplayName)

	for _, forbidden := range []string{"password", "email", "username", "access_token"} {
		assert.NotContains(t, created.Body.String(), `"`+forbidden+`"`)
	}

	updateBody := validProjectMutationRequestBody(category.Id)
	updateBody["title"] = "Canonical Updated"
	updateBody["members"] = selfLink["members"]
	updated := callProjectMutationHandler(
		t,
		UpdateProject,
		http.MethodPatch,
		"/api/projects/"+strconv.Itoa(createdResponse.Data.Id),
		updateBody,
		createdResponse.Data.Id,
		owner.Id,
		common.RoleCommonUser,
	)
	updatedResponse := decodeProjectMutationTestResponse(t, updated)
	require.True(t, updatedResponse.Success, updated.Body.String())
	require.Len(t, updatedResponse.Data.Members, 1)
	assert.Equal(t, owner.DisplayName, updatedResponse.Data.Members[0].Name)
	for _, forbidden := range []string{"password", "email", "username", "access_token"} {
		assert.NotContains(t, updated.Body.String(), `"`+forbidden+`"`)
	}

	mine := callProjectMutationHandler(
		t,
		ListMyProjects,
		http.MethodGet,
		"/api/projects/mine",
		nil,
		0,
		owner.Id,
		common.RoleCommonUser,
	)
	require.Contains(t, mine.Body.String(), `"success":true`, mine.Body.String())
	require.Contains(t, mine.Body.String(), `"owner"`, mine.Body.String())
	for _, forbidden := range []string{"password", "email", "username", "access_token"} {
		assert.NotContains(t, mine.Body.String(), `"`+forbidden+`"`)
	}
}

func TestProjectMutationControllerCategoryUnavailable(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := useProjectMutationTestDB(t)
	owner := model.User{Username: "unavailable-category-owner", Password: "unused", AffCode: "unavailable-category-owner-aff"}
	require.NoError(t, db.Create(&owner).Error)
	category := model.ProjectCategory{Name: "Unavailable", Enabled: false}
	require.NoError(t, db.Create(&category).Error)

	recorder := callProjectMutationHandler(
		t,
		CreateProject,
		http.MethodPost,
		"/api/projects",
		validProjectMutationRequestBody(category.Id),
		0,
		owner.Id,
		common.RoleCommonUser,
	)
	response := decodeProjectMutationTestResponse(t, recorder)
	assert.False(t, response.Success)
	assert.Equal(t, ProjectCategoryUnavailableMessage, response.MessageKey)
}

func TestProjectMutationControllerRejectsNonPositiveCategoryID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := useProjectMutationTestDB(t)
	owner := model.User{Username: "invalid-category-id-owner", Password: "unused", AffCode: "invalid-category-id-owner-aff"}
	require.NoError(t, db.Create(&owner).Error)
	category := model.ProjectCategory{Name: "Original Category", Enabled: true}
	require.NoError(t, db.Create(&category).Error)
	project := model.Project{
		OwnerId:           owner.Id,
		CategoryId:        category.Id,
		Title:             "Original Project",
		Summary:           "Original summary",
		Description:       "Original description",
		PublicationStatus: model.ProjectPublicationStatusDraft,
		DevelopmentStatus: model.ProjectDevelopmentStatusDeveloping,
	}
	require.NoError(t, db.Create(&project).Error)

	for _, categoryID := range []int{0, -1} {
		t.Run(strconv.Itoa(categoryID), func(t *testing.T) {
			createBody := validProjectMutationRequestBody(categoryID)
			create := callProjectMutationHandler(
				t,
				CreateProject,
				http.MethodPost,
				"/api/projects",
				createBody,
				0,
				owner.Id,
				common.RoleCommonUser,
			)
			createResponse := decodeProjectMutationTestResponse(t, create)
			assert.False(t, createResponse.Success)
			assert.Equal(t, ProjectInvalidCategoryIDMessage, createResponse.MessageKey)

			recorder := callProjectMutationHandler(
				t,
				UpdateProject,
				http.MethodPatch,
				"/api/projects/"+strconv.Itoa(project.Id),
				map[string]any{"category_id": categoryID},
				project.Id,
				owner.Id,
				common.RoleCommonUser,
			)
			response := decodeProjectMutationTestResponse(t, recorder)
			assert.False(t, response.Success)
			assert.Equal(t, ProjectInvalidCategoryIDMessage, response.MessageKey)

			var stored model.Project
			require.NoError(t, db.First(&stored, project.Id).Error)
			assert.Equal(t, category.Id, stored.CategoryId)
		})
	}
}

func TestProjectMutationControllerMapsCollectionErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := useProjectMutationTestDB(t)
	owner := model.User{Username: "collection-errors-owner", Password: "unused", AffCode: "collection-errors-owner-aff"}
	require.NoError(t, db.Create(&owner).Error)
	category := model.ProjectCategory{Name: "Collection Errors", Enabled: true}
	require.NoError(t, db.Create(&category).Error)

	for _, tc := range []struct {
		name       string
		mutate     func(map[string]any)
		messageKey string
	}{
		{
			name: "too many members",
			mutate: func(body map[string]any) {
				members := make([]map[string]any, 21)
				for i := range members {
					members[i] = map[string]any{"name": "Member", "role": "Maintainer"}
				}
				body["members"] = members
			},
			messageKey: ProjectTooManyMembersMessage,
		},
		{
			name: "too many images",
			mutate: func(body map[string]any) {
				images := make([]map[string]any, 9)
				for i := range images {
					images[i] = map[string]any{"url": "/api/project-images/" + strconv.Itoa(i) + ".png"}
				}
				body["images"] = images
			},
			messageKey: ProjectTooManyImagesMessage,
		},
		{
			name: "comma in technology",
			mutate: func(body map[string]any) {
				body["tech_stack"] = []string{"Go,React"}
			},
			messageKey: ProjectListEntryContainsCommaMessage,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := validProjectMutationRequestBody(category.Id)
			tc.mutate(body)
			recorder := callProjectMutationHandler(
				t,
				CreateProject,
				http.MethodPost,
				"/api/projects",
				body,
				0,
				owner.Id,
				common.RoleCommonUser,
			)
			response := decodeProjectMutationTestResponse(t, recorder)
			assert.False(t, response.Success)
			assert.Equal(t, tc.messageKey, response.MessageKey)
		})
	}
}

func TestProjectMutationControllerOwnershipAndAdminOverride(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := useProjectMutationTestDB(t)
	owner := model.User{Username: "ownership-owner", Password: "unused", AffCode: "ownership-owner-aff"}
	other := model.User{Username: "ownership-other", Password: "unused", AffCode: "ownership-other-aff"}
	admin := model.User{
		Username: "ownership-admin",
		Password: "unused",
		AffCode:  "ownership-admin-aff",
		Role:     common.RoleAdminUser,
	}
	require.NoError(t, db.Create(&owner).Error)
	require.NoError(t, db.Create(&other).Error)
	require.NoError(t, db.Create(&admin).Error)
	category := model.ProjectCategory{Name: "Ownership", Enabled: true}
	require.NoError(t, db.Create(&category).Error)
	project := model.Project{
		OwnerId:           owner.Id,
		CategoryId:        category.Id,
		Title:             "Owned Project",
		Summary:           "Owned summary",
		Description:       "Owned description",
		PublicationStatus: model.ProjectPublicationStatusDraft,
		DevelopmentStatus: model.ProjectDevelopmentStatusDeveloping,
	}
	require.NoError(t, db.Create(&project).Error)

	updateBody := validProjectMutationRequestBody(category.Id)
	forbiddenUpdate := callProjectMutationHandler(
		t,
		UpdateProject,
		http.MethodPatch,
		"/api/projects/"+strconv.Itoa(project.Id),
		updateBody,
		project.Id,
		other.Id,
		common.RoleCommonUser,
	)
	response := decodeProjectMutationTestResponse(t, forbiddenUpdate)
	assert.False(t, response.Success)
	assert.Equal(t, ProjectForbiddenMessage, response.MessageKey)

	forbiddenDelete := callProjectMutationHandler(
		t,
		DeleteProject,
		http.MethodDelete,
		"/api/projects/"+strconv.Itoa(project.Id),
		nil,
		project.Id,
		other.Id,
		common.RoleCommonUser,
	)
	response = decodeProjectMutationTestResponse(t, forbiddenDelete)
	assert.False(t, response.Success)
	assert.Equal(t, ProjectForbiddenMessage, response.MessageKey)

	updateBody["title"] = "Admin Updated"
	adminUpdate := callProjectMutationHandler(
		t,
		UpdateProject,
		http.MethodPatch,
		"/api/projects/"+strconv.Itoa(project.Id),
		updateBody,
		project.Id,
		admin.Id,
		common.RoleAdminUser,
	)
	response = decodeProjectMutationTestResponse(t, adminUpdate)
	require.True(t, response.Success, adminUpdate.Body.String())
	assert.Equal(t, "Admin Updated", response.Data.Title)
	assert.Equal(t, owner.Id, response.Data.OwnerId)

	adminDelete := callProjectMutationHandler(
		t,
		DeleteProject,
		http.MethodDelete,
		"/api/projects/"+strconv.Itoa(project.Id),
		nil,
		project.Id,
		admin.Id,
		common.RoleAdminUser,
	)
	require.Contains(t, adminDelete.Body.String(), `"success":true`, adminDelete.Body.String())
	assert.ErrorIs(t, db.First(&model.Project{}, project.Id).Error, gorm.ErrRecordNotFound)

	var auditLogs []model.AuditLog
	require.NoError(t, model.LOG_DB.
		Where("action IN ?", []string{"project.admin_update", "project.admin_delete"}).
		Order("id ASC").
		Find(&auditLogs).Error)
	require.Len(t, auditLogs, 2)
	assert.Equal(t, "project.admin_update", auditLogs[0].Action)
	assert.Equal(t, "project.admin_delete", auditLogs[1].Action)
	for _, auditLog := range auditLogs {
		require.NotNil(t, auditLog.Other.Op)
		assert.JSONEq(t, strconv.Itoa(owner.Id), string(auditLog.Other.Op.Params["target_user_id"].(json.RawMessage)))
	}
}

func TestProjectMutationControllerStatusOnlyUpdatePreservesFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := useProjectMutationTestDB(t)
	owner := model.User{Username: "status-only-owner", Password: "unused", AffCode: "status-only-owner-aff"}
	require.NoError(t, db.Create(&owner).Error)
	category := model.ProjectCategory{Name: "Status Only", Enabled: true}
	require.NoError(t, db.Create(&category).Error)
	project := model.Project{
		OwnerId:           owner.Id,
		CategoryId:        category.Id,
		Title:             "Status Only Project",
		Summary:           "Status only summary",
		Description:       "Status only description",
		RepositoryUrl:     "https://example.com/repository",
		PublicationStatus: model.ProjectPublicationStatusPublished,
		DevelopmentStatus: model.ProjectDevelopmentStatusMaintained,
	}
	require.NoError(t, db.Create(&project).Error)
	require.NoError(t, db.Create(&model.ProjectMember{
		ProjectId: project.Id,
		Name:      "Existing Member",
		Role:      "Maintainer",
	}).Error)
	require.NoError(t, db.Create(&model.ProjectImage{
		ProjectId: project.Id,
		Url:       "/api/project-images/existing.png",
	}).Error)

	recorder := callProjectMutationHandler(
		t,
		UpdateProject,
		http.MethodPatch,
		"/api/projects/"+strconv.Itoa(project.Id),
		map[string]any{"publication_status": model.ProjectPublicationStatusUnlisted},
		project.Id,
		owner.Id,
		common.RoleCommonUser,
	)
	response := decodeProjectMutationTestResponse(t, recorder)
	require.True(t, response.Success, recorder.Body.String())
	assert.Equal(t, model.ProjectPublicationStatusUnlisted, response.Data.PublicationStatus)
	assert.Equal(t, project.Title, response.Data.Title)
	assert.Equal(t, project.Summary, response.Data.Summary)
	assert.Equal(t, project.Description, response.Data.Description)
	assert.Equal(t, project.RepositoryUrl, response.Data.RepositoryUrl)
	require.Len(t, response.Data.Members, 1)
	require.Len(t, response.Data.Images, 1)
}

func TestProjectMutationControllerMapsBudgetErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := useProjectMutationTestDB(t)
	owner := model.User{Username: "budget-controller-owner", Password: "unused", AffCode: "budget-controller-owner-aff"}
	require.NoError(t, db.Create(&owner).Error)
	category := model.ProjectCategory{Name: "Budget Controller", Enabled: true}
	require.NoError(t, db.Create(&category).Error)
	body := validProjectMutationRequestBody(category.Id)
	body["description"] = strings.Repeat("a", model.ProjectDescriptionMaxBytes+1)

	recorder := callProjectMutationHandler(
		t,
		CreateProject,
		http.MethodPost,
		"/api/projects",
		body,
		0,
		owner.Id,
		common.RoleCommonUser,
	)
	response := decodeProjectMutationTestResponse(t, recorder)
	assert.False(t, response.Success)
	assert.Equal(t, ProjectDescriptionTooLongMessage, response.MessageKey)
}

func TestProjectImageUploadAcceptsStaticFormatsAndServesThem(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := useProjectMutationTestDB(t)
	testCases := []struct {
		name        string
		filename    string
		data        func(*testing.T) []byte
		contentType string
		extension   string
		width       int
		height      int
	}{
		{name: "jpeg", filename: "original.bin", data: projectImageTestJPEG, contentType: "image/jpeg", extension: ".jpg", width: 2, height: 2},
		{name: "png", filename: "original.txt", data: projectImageTestPNG, contentType: "image/png", extension: ".png", width: 2, height: 2},
		{name: "webp", filename: "original.dat", data: projectImageTestWebP, contentType: "image/webp", extension: ".webp", width: 1, height: 1},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			directory := t.TempDir()
			t.Setenv("PROJECT_IMAGE_DIR", directory)
			data := testCase.data(t)

			recorder := callProjectImageUpload(t, testCase.filename, data)
			require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
			var response struct {
				Success bool                       `json:"success"`
				Data    projectImageUploadResponse `json:"data"`
			}
			require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response), recorder.Body.String())
			require.True(t, response.Success)
			require.True(t, strings.HasPrefix(response.Data.Url, "/api/project-images/"), response.Data.Url)

			filename := strings.TrimPrefix(response.Data.Url, "/api/project-images/")
			assert.True(t, service.IsProjectImageFilename(filename), filename)
			assert.True(t, strings.HasSuffix(filename, testCase.extension), filename)
			assert.NotContains(t, filename, testCase.filename)

			entries, err := os.ReadDir(directory)
			require.NoError(t, err)
			require.Len(t, entries, 1)
			assert.Equal(t, filename, entries[0].Name())

			served := callProjectImageGet(filename)
			require.Equal(t, http.StatusOK, served.Code, served.Body.String())
			assert.Equal(t, testCase.contentType, served.Header().Get("Content-Type"))
			assert.Equal(t, data, served.Body.Bytes())

			stored, err := os.ReadFile(filepath.Join(directory, filename))
			require.NoError(t, err)
			assert.Equal(t, data, stored)

			var upload model.ProjectImageUpload
			require.NoError(t, db.Where("filename = ?", filename).First(&upload).Error)
			assert.Equal(t, 42, upload.UploaderId)
			assert.EqualValues(t, len(data), upload.Size)
			assert.Equal(t, testCase.contentType, upload.MimeType)
			assert.Equal(t, testCase.width, upload.Width)
			assert.Equal(t, testCase.height, upload.Height)
			assert.Equal(t, model.ProjectImageUploadStatusPending, upload.Status)
		})
	}
}

func TestProjectImageUploadRejectsInvalidFiles(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("PROJECT_IMAGE_DIR", t.TempDir())
	validPNG := projectImageTestPNG(t)
	testCases := []struct {
		name       string
		filename   string
		data       []byte
		wantStatus int
		wantKey    string
	}{
		{
			name:       "unsupported SVG content",
			filename:   "disguised.png",
			data:       []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`),
			wantStatus: http.StatusUnsupportedMediaType,
			wantKey:    ProjectImageUnsupportedTypeMessage,
		},
		{
			name:       "animated PNG",
			filename:   "animated.png",
			data:       projectImageTestAnimatedPNG(t),
			wantStatus: http.StatusUnsupportedMediaType,
			wantKey:    ProjectImageUnsupportedTypeMessage,
		},
		{
			name:       "animated WebP",
			filename:   "animated.webp",
			data:       projectImageTestAnimatedWebP(t),
			wantStatus: http.StatusUnsupportedMediaType,
			wantKey:    ProjectImageUnsupportedTypeMessage,
		},
		{
			name:       "empty file",
			filename:   "empty.png",
			data:       nil,
			wantStatus: http.StatusBadRequest,
			wantKey:    ProjectImageEmptyMessage,
		},
		{
			name:       "oversized file",
			filename:   "large.png",
			data:       bytes.Repeat([]byte{0x01}, int(service.ProjectImageMaxBytes)+1),
			wantStatus: http.StatusRequestEntityTooLarge,
			wantKey:    ProjectImageTooLargeMessage,
		},
		{
			name:       "width exceeds maximum",
			filename:   "wide.png",
			data:       projectImageTestPNGWithDimensions(t, 8193, 1),
			wantStatus: http.StatusUnprocessableEntity,
			wantKey:    ProjectImageDimensionsTooLargeMessage,
		},
		{
			name:       "pixel count exceeds maximum",
			filename:   "pixels.png",
			data:       projectImageTestPNGWithDimensions(t, 8192, 4884),
			wantStatus: http.StatusUnprocessableEntity,
			wantKey:    ProjectImageDimensionsTooLargeMessage,
		},
		{
			name:       "filename traversal",
			filename:   "../traversal.png",
			data:       validPNG,
			wantStatus: http.StatusBadRequest,
			wantKey:    ProjectImageInvalidFilenameMessage,
		},
		{
			name:       "windows filename traversal",
			filename:   `..\traversal.png`,
			data:       validPNG,
			wantStatus: http.StatusBadRequest,
			wantKey:    ProjectImageInvalidFilenameMessage,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			recorder := callProjectImageUpload(t, testCase.filename, testCase.data)
			assert.Equal(t, testCase.wantStatus, recorder.Code, recorder.Body.String())
			var response struct {
				MessageKey string `json:"message_key"`
			}
			require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response), recorder.Body.String())
			assert.Equal(t, testCase.wantKey, response.MessageKey)
		})
	}
}

func TestProjectImageUploadRejectsMalformedAndMultipleFileRequests(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("PROJECT_IMAGE_DIR", t.TempDir())

	t.Run("malformed multipart", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodPost, "/api/projects/images", strings.NewReader("not multipart"))
		request.Header.Set("Content-Type", "multipart/form-data")
		context, _ := gin.CreateTestContext(recorder)
		context.Request = request
		UploadProjectImage(context)

		assert.Equal(t, http.StatusBadRequest, recorder.Code)
		assert.Contains(t, recorder.Body.String(), ProjectImageInvalidRequestMessage)
	})

	t.Run("multiple files", func(t *testing.T) {
		pngData := projectImageTestPNG(t)
		recorder, request := projectImageMultipartRequest(t, []struct {
			filename string
			data     []byte
		}{
			{filename: "one.png", data: pngData},
			{filename: "two.png", data: pngData},
		})
		context, _ := gin.CreateTestContext(recorder)
		context.Request = request
		UploadProjectImage(context)

		assert.Equal(t, http.StatusBadRequest, recorder.Code)
		assert.Contains(t, recorder.Body.String(), ProjectImageMultipleFilesMessage)
	})

	t.Run("wrong field name", func(t *testing.T) {
		var body bytes.Buffer
		writer := multipart.NewWriter(&body)
		part, err := writer.CreateFormFile("image", "screenshot.png")
		require.NoError(t, err)
		_, err = part.Write(projectImageTestPNG(t))
		require.NoError(t, err)
		require.NoError(t, writer.Close())
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodPost, "/api/projects/images", &body)
		request.Header.Set("Content-Type", writer.FormDataContentType())
		context, _ := gin.CreateTestContext(recorder)
		context.Request = request
		context.Set("id", 42)
		UploadProjectImage(context)

		assert.Equal(t, http.StatusBadRequest, recorder.Code)
		assert.Contains(t, recorder.Body.String(), ProjectImageInvalidFieldMessage)
	})
}

func TestProjectImageServingRejectsTraversalAndDisguisedFiles(t *testing.T) {
	gin.SetMode(gin.TestMode)
	directory := t.TempDir()
	parent := filepath.Dir(directory)
	require.NoError(t, os.WriteFile(filepath.Join(parent, "secret.png"), projectImageTestPNG(t), 0o600))
	t.Setenv("PROJECT_IMAGE_DIR", directory)

	traversal := callProjectImageGet("../secret.png")
	assert.Equal(t, http.StatusBadRequest, traversal.Code)
	assert.NotContains(t, traversal.Body.String(), "secret")

	disguisedFilename := strings.Repeat("a", 32) + ".png"
	require.NoError(t, os.WriteFile(filepath.Join(directory, disguisedFilename), []byte("not an image"), 0o600))
	disguised := callProjectImageGet(disguisedFilename)
	assert.Equal(t, http.StatusNotFound, disguised.Code)
	assert.NotContains(t, disguised.Body.String(), "not an image")

	symlinkFilename := strings.Repeat("b", 32) + ".png"
	if err := os.Symlink(filepath.Join(parent, "secret.png"), filepath.Join(directory, symlinkFilename)); err == nil {
		symlink := callProjectImageGet(symlinkFilename)
		assert.Equal(t, http.StatusNotFound, symlink.Code)
	}
}

func TestProjectImageStorageRejectsSymlinkedDirectory(t *testing.T) {
	gin.SetMode(gin.TestMode)
	target := t.TempDir()
	parent := t.TempDir()
	alias := filepath.Join(parent, "project-images")
	if err := os.Symlink(target, alias); err != nil {
		t.Skipf("symlink is unavailable: %v", err)
	}
	t.Setenv("PROJECT_IMAGE_DIR", alias)

	recorder := callProjectImageUpload(t, "screenshot.png", projectImageTestPNG(t))
	assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	assert.Contains(t, recorder.Body.String(), ProjectImageStorageUnavailableMessage)
}

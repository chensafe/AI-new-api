package controller

import (
	"strconv"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/service"

	"github.com/gin-gonic/gin"
)

type projectLikeResponse struct {
	Liked     bool  `json:"liked"`
	LikeCount int64 `json:"like_count"`
}

var (
	recordProjectView  = service.RecordProjectView
	projectLikedByUser = service.ProjectLikedByUser
)

func LikeProject(c *gin.Context) {
	projectID, ok := parseProjectMutationID(c)
	if !ok {
		return
	}
	result, err := service.LikeProject(projectID, c.GetInt("id"))
	if err != nil {
		writeProjectMutationError(c, err)
		return
	}
	common.ApiSuccess(c, projectLikeResponse{
		Liked:     result.Liked,
		LikeCount: result.LikeCount,
	})
}

func UnlikeProject(c *gin.Context) {
	projectID, ok := parseProjectMutationID(c)
	if !ok {
		return
	}
	result, err := service.UnlikeProject(projectID, c.GetInt("id"))
	if err != nil {
		writeProjectMutationError(c, err)
		return
	}
	common.ApiSuccess(c, projectLikeResponse{
		Liked:     result.Liked,
		LikeCount: result.LikeCount,
	})
}

func projectViewerKey(c *gin.Context) string {
	if userID := c.GetInt("id"); userID > 0 {
		return "user:" + strconv.Itoa(userID)
	}
	return "ip:" + c.ClientIP()
}

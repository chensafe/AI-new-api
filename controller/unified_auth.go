/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
package controller

import (
	"errors"
	"regexp"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/middleware"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// 学生统一认证登录。管理员仍走原有本地账号密码流程；
// 学生凭统一认证平台的学号密码登录，本系统只保存姓名与学号（及平台稳定 ID），
// 不保存学生密码，也不保存平台 token。
var studentIdPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{4,32}$`)

type studentLoginRequest struct {
	StudentId string `json:"studentId"`
	Password  string `json:"password"`
}

func StudentUnifiedLogin(c *gin.Context) {
	var request studentLoginRequest
	if err := common.DecodeJson(c.Request.Body, &request); err != nil {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	studentId := strings.TrimSpace(request.StudentId)
	password := request.Password
	if studentId == "" || password == "" || len(password) > 128 || !studentIdPattern.MatchString(studentId) {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	unifiedStudentLoginFlow(c, studentId, password)
}

// unifiedStudentLoginFlow 完成统一认证登录：平台换取身份 → 查找/创建本地学生账号 → 建立会话。
func unifiedStudentLoginFlow(c *gin.Context, studentId string, password string) {
	middleware.TrackLoginIPAbuseAccount(c, "student:"+studentId)
	c.Set("login_method", "unified_student")

	token, name, err := service.UnifiedStudentLogin(studentId, password)
	if err != nil {
		common.SysLog(common.LogText("unified auth login failed for student %s: %v", studentId, err))
		common.ApiErrorT(c, service.UnifiedAuthErrorMessage(err))
		return
	}
	// 平台 token 仅在本次请求内存中换取身份，换完即弃。
	if err := service.ValidateUnifiedAuthToken(token); err != nil {
		common.SysLog(common.LogText("unified auth token validation failed for student %s: %v", studentId, err))
		common.ApiErrorT(c, service.UnifiedAuthErrorMessage(err))
		return
	}
	platformId, err := service.GetUnifiedStudentDbId(token)
	if err != nil || platformId <= 0 {
		common.SysLog(common.LogText("unified auth student id lookup failed for student %s: %v", studentId, err))
		common.ApiErrorT(c, service.UnifiedAuthErrorMessage(err))
		return
	}

	studentKey := model.FormatStudentKey(platformId)
	user, err := model.GetUserByStudentId(studentKey)
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			common.SysLog(common.LogText("unified auth database error for student %s: %v", studentId, err))
			common.ApiErrorT(c, "Database error, please contact the administrator")
			return
		}
		if !common.RegisterEnabled {
			common.ApiErrorT(c, "New user registration has been disabled by administrator")
			return
		}
		user, err = createStudentUser(studentKey, studentId, name)
		if err != nil {
			common.SysLog(common.LogText("unified auth user creation failed for student %s: %v", studentId, err))
			common.ApiErrorT(c, "Database error, please contact the administrator")
			return
		}
	}

	if user.Status != common.UserStatusEnabled {
		common.ApiErrorT(c, "User has been banned")
		return
	}

	setupLogin(user, nil, c)
}

// createStudentUser 以学号为用户名创建本地账号，姓名存入 display_name，
// 平台稳定 ID 存入 student_id 作为后续登录的绑定标识。学号被占用时退化为
// student_<平台ID>，避免与已有本地账号冲突。
func createStudentUser(studentKey string, studentId string, name string) (*model.User, error) {
	user := &model.User{
		Username:    studentId,
		DisplayName: truncateStudentName(name),
		StudentId:   studentKey,
		Role:        common.RoleCommonUser,
		Status:      common.UserStatusEnabled,
	}
	if len(user.Username) > model.UserNameMaxLength {
		user.Username = studentKey
	}
	exists, err := model.CheckUserExistOrDeleted(user.Username, "")
	if err == nil && exists {
		user.Username = studentKey
	}
	if user.DisplayName == "" {
		user.DisplayName = "Student " + studentId
	}
	if err := user.Insert(0); err != nil {
		return nil, err
	}
	return user, nil
}

func truncateStudentName(name string) string {
	name = strings.TrimSpace(name)
	runes := []rune(name)
	if len(runes) > model.UserNameMaxLength {
		runes = runes[:model.UserNameMaxLength]
	}
	return string(runes)
}

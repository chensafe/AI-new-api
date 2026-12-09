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
package service

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/QuantumNous/new-api/common"
)

// 统一认证平台客户端。凭据只在本服务内转发给平台，不落库、不写日志；
// 平台 token 只用于服务端换取学生身份（姓名、平台数据库 ID），不保存、不下发。
var (
	UnifiedAuthBaseURL     = common.GetEnvOrDefaultString("UNIFIED_AUTH_BASE_URL", "http://10.0.48.168:7001")
	UnifiedAuthRegisterURL = common.GetEnvOrDefaultString("UNIFIED_AUTH_REGISTER_URL", "https://1231ye546ts77.vicp.fun/#/login/desktop")

	unifiedAuthClient = &http.Client{Timeout: 10 * time.Second}
)

var (
	// ErrUnifiedAuthRejected 统一认证平台明确拒绝（密码错误、token 无效等认证失败）。
	ErrUnifiedAuthRejected = errors.New("unified auth rejected")
	// ErrUnifiedAuthUnavailable 平台不可达、5xx 或响应格式异常。
	ErrUnifiedAuthUnavailable = errors.New("unified auth unavailable")
)

type unifiedAuthEnvelope struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

func unifiedAuthRequest(method, requestURL string, body io.Reader, contentType string) (*unifiedAuthEnvelope, error) {
	req, err := http.NewRequest(method, requestURL, body)
	if err != nil {
		return nil, ErrUnifiedAuthUnavailable
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	res, err := unifiedAuthClient.Do(req)
	if err != nil {
		return nil, ErrUnifiedAuthUnavailable
	}
	defer res.Body.Close()
	var envelope unifiedAuthEnvelope
	if err := common.DecodeJson(res.Body, &envelope); err != nil {
		return nil, ErrUnifiedAuthUnavailable
	}
	return &envelope, nil
}

func classifyUnifiedAuthError(envelope *unifiedAuthEnvelope) error {
	if envelope.Code == 200 {
		return nil
	}
	switch envelope.Code {
	case 401, 403:
		return ErrUnifiedAuthRejected
	default:
		return ErrUnifiedAuthUnavailable
	}
}

// UnifiedStudentLogin 用学号密码换取统一认证 token 和学生姓名。
func UnifiedStudentLogin(studentId, password string) (token string, name string, err error) {
	payload, err := common.Marshal(map[string]string{
		"studentId": studentId,
		"password":  password,
	})
	if err != nil {
		return "", "", ErrUnifiedAuthUnavailable
	}
	envelope, err := unifiedAuthRequest(
		http.MethodPost,
		UnifiedAuthBaseURL+"/api/v1/students/login",
		bytes.NewReader(payload),
		"application/json",
	)
	if err != nil {
		return "", "", err
	}
	if err := classifyUnifiedAuthError(envelope); err != nil {
		return "", "", err
	}
	data, ok := envelope.Data.(map[string]any)
	if !ok {
		return "", "", ErrUnifiedAuthUnavailable
	}
	token, _ = data["token"].(string)
	name, _ = data["name"].(string)
	if token == "" {
		return "", "", ErrUnifiedAuthUnavailable
	}
	return token, name, nil
}

// ValidateUnifiedAuthToken 校验统一认证 token，无效或过期返回 ErrUnifiedAuthRejected。
func ValidateUnifiedAuthToken(token string) error {
	requestURL := UnifiedAuthBaseURL + "/api/v1/students/validation-token?token=" + url.QueryEscape(token)
	envelope, err := unifiedAuthRequest(http.MethodPost, requestURL, nil, "")
	if err != nil {
		return err
	}
	if err := classifyUnifiedAuthError(envelope); err != nil {
		return err
	}
	if valid, ok := envelope.Data.(bool); !ok || !valid {
		return ErrUnifiedAuthRejected
	}
	return nil
}

// GetUnifiedStudentDbId 读取学生在统一认证平台数据库中的稳定 ID。
func GetUnifiedStudentDbId(token string) (int64, error) {
	requestURL := UnifiedAuthBaseURL + "/api/v1/students/get-student-database-table-id?token=" + url.QueryEscape(token)
	envelope, err := unifiedAuthRequest(http.MethodGet, requestURL, nil, "")
	if err != nil {
		return 0, err
	}
	if err := classifyUnifiedAuthError(envelope); err != nil {
		return 0, err
	}
	switch value := envelope.Data.(type) {
	case float64:
		return int64(value), nil
	case string:
		parsed, parseErr := strconv.ParseInt(value, 10, 64)
		if parseErr != nil {
			return 0, ErrUnifiedAuthUnavailable
		}
		return parsed, nil
	default:
		return 0, ErrUnifiedAuthUnavailable
	}
}

// UnifiedAuthErrorMessage 把平台错误转换为返回给用户的通用提示。
// 认证失败返回与本地登录一致的模糊文案，避免暴露账号是否存在。
func UnifiedAuthErrorMessage(err error) string {
	if errors.Is(err, ErrUnifiedAuthUnavailable) {
		return "The unified authentication platform is temporarily unavailable, please try again later"
	}
	return "Student ID or password is incorrect"
}

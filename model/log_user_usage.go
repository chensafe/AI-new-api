package model

import (
	"context"
	"slices"

	"github.com/QuantumNous/new-api/common"
)

// UserUsageSummary is one user's aggregated consume-log usage for an export.
type UserUsageSummary struct {
	UserId         int    `json:"user_id"`
	Name           string `json:"name"`
	StudentId      string `json:"student_id"`
	InputTokens    int64  `json:"input_tokens"`
	CacheHitTokens int64  `json:"cache_hit_tokens"`
	OutputTokens   int64  `json:"output_tokens"`
	TotalTokens    int64  `json:"total_tokens"`
}

type userUsageAggregate struct {
	username       string
	inputTokens    int64
	cacheHitTokens int64
	outputTokens   int64
	totalTokens    int64
}

type userUsageLogFields struct {
	CacheTokens int64 `json:"cache_tokens"`
	TotalTokens int64 `json:"total_tokens"`
}

// SumUserUsageByTimeRange aggregates consume logs by user. The end timestamp is
// exclusive so a calendar-month export can end at the next month's first second.
func SumUserUsageByTimeRange(ctx context.Context, startTimestamp int64, endTimestamp int64) ([]UserUsageSummary, error) {
	rows, err := LOG_DB.WithContext(ctx).
		Model(&Log{}).
		Select("user_id, username, prompt_tokens, completion_tokens, other").
		Where("type = ?", LogTypeConsume).
		Where("created_at >= ? AND created_at < ?", startTimestamp, endTimestamp).
		Order("user_id asc").
		Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	aggregates := make(map[int]*userUsageAggregate)
	for rows.Next() {
		var log Log
		if err := LOG_DB.ScanRows(rows, &log); err != nil {
			return nil, err
		}
		aggregate := aggregates[log.UserId]
		if aggregate == nil {
			aggregate = &userUsageAggregate{username: log.Username}
			aggregates[log.UserId] = aggregate
		}
		if aggregate.username == "" {
			aggregate.username = log.Username
		}

		var metrics userUsageLogFields
		if log.Other != "" {
			_ = common.UnmarshalJsonStr(log.Other, &metrics)
		}
		totalTokens := metrics.TotalTokens
		if totalTokens == 0 {
			totalTokens = int64(log.PromptTokens + log.CompletionTokens)
		}
		aggregate.inputTokens += int64(log.PromptTokens)
		aggregate.cacheHitTokens += metrics.CacheTokens
		aggregate.outputTokens += int64(log.CompletionTokens)
		aggregate.totalTokens += totalTokens
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if len(aggregates) == 0 {
		return []UserUsageSummary{}, nil
	}

	userIds := make([]int, 0, len(aggregates))
	for userId := range aggregates {
		userIds = append(userIds, userId)
	}
	slices.Sort(userIds)

	var users []User
	if err := DB.Select("id, username, display_name").
		Where("id IN ?", userIds).
		Find(&users).Error; err != nil {
		return nil, err
	}
	usersById := make(map[int]User, len(users))
	for _, user := range users {
		usersById[user.Id] = user
	}

	summaries := make([]UserUsageSummary, 0, len(userIds))
	for _, userId := range userIds {
		aggregate := aggregates[userId]
		user := usersById[userId]
		studentId := user.Username
		if studentId == "" {
			studentId = aggregate.username
		}
		summaries = append(summaries, UserUsageSummary{
			UserId:         userId,
			Name:           user.DisplayName,
			StudentId:      studentId,
			InputTokens:    aggregate.inputTokens,
			CacheHitTokens: aggregate.cacheHitTokens,
			OutputTokens:   aggregate.outputTokens,
			TotalTokens:    aggregate.totalTokens,
		})
	}
	return summaries, nil
}

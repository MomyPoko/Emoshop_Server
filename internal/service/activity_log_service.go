package service

import (
	"context"
	"emoshop/internal/config"
	"emoshop/internal/model"
	"emoshop/internal/repository"
	"fmt"
	"time"
)

type ActivityLogService interface {
	InsertLog(ctx context.Context, input model.ActivityLog) (*model.ActivityLog, error) 
}

type activityLogService struct {
	db		repository.ActivityLogRepository
	config	config.ActivityLogConfig
}

func NewActivityLogService(db repository.ActivityLogRepository, config config.ActivityLogConfig) ActivityLogService {
	return &activityLogService{
		db: db,
		config: config,
	}
}

func (s *activityLogService) InsertLog(ctx context.Context, input model.ActivityLog) (*model.ActivityLog, error) {
	log := model.ActivityLog{
		Username:  input.Username,
		LoginTime: time.Now(),
	}

	fmt.Printf("received log request for user: %s at %s\n", log.Username, log.LoginTime)

	err := s.db.InsertLog(ctx, log)
	if err != nil {
		return nil, fmt.Errorf("failed to Insert log activity: %w", err)
	}

	return &log, nil
}

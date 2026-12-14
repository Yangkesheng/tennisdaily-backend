package service

import (
	"time"

	"tennisdaily-backend/internal/model"
	"tennisdaily-backend/internal/repository"
)

type AdminAnalyticsService struct {
	repo *repository.AdminAnalyticsRepository
}

func NewAdminAnalyticsService(repo *repository.AdminAnalyticsRepository) *AdminAnalyticsService {
	return &AdminAnalyticsService{repo: repo}
}

func (s *AdminAnalyticsService) Daily(startDate, endDate string) (*model.AdminAnalyticsResponse, error) {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		return nil, err
	}
	start, err := time.ParseInLocation("2006-01-02", startDate, loc)
	if err != nil {
		return nil, ErrInvalidRequest
	}
	endInclusive, err := time.ParseInLocation("2006-01-02", endDate, loc)
	if err != nil || endInclusive.Before(start) {
		return nil, ErrInvalidRequest
	}
	if endInclusive.Sub(start) > 365*24*time.Hour {
		return nil, ErrInvalidRequest
	}
	end := endInclusive.AddDate(0, 0, 1)
	days, unregisteredOpeners, usersAtStart, usersAtEnd, err := s.repo.Daily(start, end)
	if err != nil {
		return nil, err
	}
	totalUsers, err := s.repo.TotalUsers()
	if err != nil {
		return nil, err
	}
	first, counts, err := s.repo.DailyOpeners(start, end)
	if err != nil {
		return nil, err
	}
	now := time.Now().In(loc)
	applyDailyOpeners(days, first, now.Format(time.DateOnly), counts)
	return &model.AdminAnalyticsResponse{
		StartDate: startDate, EndDate: endDate, TimeZone: "Asia/Shanghai",
		GeneratedAt: now.Format("2006-01-02 15:04:05"), TotalUsers: totalUsers,
		UsersAtStart: usersAtStart, UsersAtEnd: usersAtEnd,
		UnregisteredOpeners: unregisteredOpeners, Days: days,
	}, nil
}

func applyDailyOpeners(days []model.AdminAnalyticsDay, first, today string, counts map[string]int64) {
	for i, d := range days {
		if first != "" && d.Date >= first && d.Date <= today {
			count := counts[d.Date]
			days[i].DailyActiveUsers = &count
		}
	}
}

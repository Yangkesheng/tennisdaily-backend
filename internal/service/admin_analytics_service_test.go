package service

import (
	"tennisdaily-backend/internal/model"
	"testing"
)

func TestDailyOpenersCoverage(t *testing.T) {
	days := []model.AdminAnalyticsDay{{Date: "2026-12-10"}, {Date: "2026-12-11"}, {Date: "2026-12-12"}, {Date: "2026-12-13"}}
	applyDailyOpeners(days, "", "2026-12-12", nil)
	if days[2].DailyActiveUsers != nil {
		t.Fatal("unobserved date counted")
	}
	applyDailyOpeners(days, "2026-12-11", "2026-12-12", map[string]int64{"2026-12-11": 3})
	if days[0].DailyActiveUsers != nil || *days[1].DailyActiveUsers != 3 || *days[2].DailyActiveUsers != 0 || days[3].DailyActiveUsers != nil {
		t.Fatal("unexpected daily coverage")
	}
}

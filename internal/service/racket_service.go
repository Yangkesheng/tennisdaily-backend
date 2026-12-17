package service

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"tennisdaily-backend/internal/config"
	"tennisdaily-backend/internal/model"
	"tennisdaily-backend/internal/repository"

	"gorm.io/gorm"
)

type RacketService struct {
	adminUserIDs    []int64
	repo            *repository.RacketRepository
	userRepo        *repository.UserRepository
	contentSecurity *ContentSecurityService
	stringHealth    *config.PolyesterStringHealthResolver
	loc             *time.Location
}

func NewRacketService(repo *repository.RacketRepository, userRepo *repository.UserRepository, contentSecurity *ContentSecurityService, stringHealth *config.PolyesterStringHealthResolver, adminUserIDs []int64) *RacketService {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		loc = time.Local
	}
	return &RacketService{adminUserIDs: adminUserIDs, repo: repo, userRepo: userRepo, contentSecurity: contentSecurity, stringHealth: stringHealth, loc: loc}
}

func (s *RacketService) Brands(userID int64) ([]model.RacketBrandResponse, error) {
	items, err := s.repo.BrandList()
	if err != nil {
		return nil, err
	}
	responses := make([]model.RacketBrandResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, model.NewRacketBrandResponse(item))
	}
	return responses, nil
}

func (s *RacketService) Series(userID int64, query model.RacketSeriesQuery) ([]model.RacketSeriesResponse, error) {
	items, err := s.repo.SeriesList(query)
	if err != nil {
		return nil, err
	}
	responses := make([]model.RacketSeriesResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, model.NewRacketSeriesResponse(item))
	}
	return responses, nil
}

func (s *RacketService) Library(userID int64, query model.RacketLibraryQuery) ([]model.RacketLibraryBrandGroupResponse, error) {
	items, err := s.repo.LibraryList(query)
	if err != nil {
		return nil, err
	}

	groups := make([]model.RacketLibraryBrandGroupResponse, 0)
	brandIndex := make(map[string]int)
	for _, item := range items {
		idx, ok := brandIndex[item.Brand]
		if !ok {
			idx = len(groups)
			brandIndex[item.Brand] = idx
			groups = append(groups, model.RacketLibraryBrandGroupResponse{BrandID: item.BrandID, Brand: item.Brand, Items: []model.RacketLibraryItemResponse{}})
		}
		groups[idx].Items = append(groups[idx].Items, model.NewRacketLibraryItemResponse(item))
	}
	return groups, nil
}

func (s *RacketService) LibraryStats(userID int64, query model.RacketLibraryQuery) ([]model.RacketLibraryBrandStatsResponse, error) {
	brands, err := s.repo.LibraryBrandStats()
	if err != nil {
		return nil, err
	}
	series, err := s.repo.LibrarySeriesStats()
	if err != nil {
		return nil, err
	}

	responses := make([]model.RacketLibraryBrandStatsResponse, 0, len(brands))
	type brandStatsKey struct {
		BrandID int64
		Brand   string
	}
	brandIndex := make(map[brandStatsKey]int, len(brands))
	for _, brand := range brands {
		brandIndex[brandStatsKey{BrandID: brand.BrandID, Brand: brand.Brand}] = len(responses)
		responses = append(responses, model.RacketLibraryBrandStatsResponse{
			BrandID: brand.BrandID,
			Brand:   brand.Brand,
			Count:   brand.Count,
			Series:  []model.RacketLibrarySeriesStatsResponse{},
		})
	}
	for _, item := range series {
		idx, ok := brandIndex[brandStatsKey{BrandID: item.BrandID, Brand: item.Brand}]
		if !ok {
			continue
		}
		responses[idx].Series = append(responses[idx].Series, model.RacketLibrarySeriesStatsResponse{
			SeriesID: item.SeriesID,
			Series:   item.Series,
			Count:    item.Count,
		})
	}
	return responses, nil
}

// ---- 管理员维护球拍库 ----

// CreateLibraryItems 管理员新增球拍库条目；品牌、系列不存在时自动插入，前端无需先调用创建接口。
func (s *RacketService) CreateLibraryItems(userID int64, req model.CreateRacketLibraryRequest) (model.CreateRacketLibraryResponse, error) {
	if !IsAdminUser(userID, s.adminUserIDs) {
		return model.CreateRacketLibraryResponse{}, ErrForbidden
	}
	brandName := strings.TrimSpace(req.BrandName)
	if brandName == "" {
		return model.CreateRacketLibraryResponse{}, NewInvalidRequestError("品牌名称不能为空")
	}
	modelName := strings.TrimSpace(req.Model)
	if modelName == "" {
		return model.CreateRacketLibraryResponse{}, NewInvalidRequestError("型号不能为空")
	}
	seriesName := strings.TrimSpace(req.SeriesName)
	if seriesName == "" {
		return model.CreateRacketLibraryResponse{}, NewInvalidRequestError("系列名称不能为空")
	}
	if req.ReleaseYear <= 0 {
		return model.CreateRacketLibraryResponse{}, NewInvalidRequestError("请选择上市年份")
	}
	if req.Weight <= 0 {
		return model.CreateRacketLibraryResponse{}, NewInvalidRequestError("请选择重量")
	}
	if req.HeadSize <= 0 {
		return model.CreateRacketLibraryResponse{}, NewInvalidRequestError("请选择拍面")
	}
	stringPattern := strings.TrimSpace(req.StringPattern)
	if stringPattern == "" {
		return model.CreateRacketLibraryResponse{}, NewInvalidRequestError("请选择穿线模式")
	}

	// 按品牌名查找；不存在则插入品牌。
	brand, err := s.repo.BrandFindByName(brandName)
	if err != nil {
		return model.CreateRacketLibraryResponse{}, err
	}
	if brand == nil {
		brand = &model.RacketBrand{Name: brandName}
		if err := s.repo.CreateBrand(brand); err != nil {
			// 并发或重复创建时（唯一键冲突），重新查找并复用已有品牌。
			existing, findErr := s.repo.BrandFindByName(brandName)
			if findErr != nil || existing == nil {
				return model.CreateRacketLibraryResponse{}, err
			}
			brand = existing
		}
	}

	// 按 品牌+系列名 查找；不存在则插入系列。
	series, err := s.repo.SeriesFindUnique(brand.ID, seriesName)
	if err != nil {
		return model.CreateRacketLibraryResponse{}, err
	}
	if series == nil {
		series = &model.RacketSeries{BrandID: brand.ID, Name: seriesName}
		if err := s.repo.CreateSeries(series); err != nil {
			// 并发或重复创建时（唯一键冲突），重新查找并复用已有系列。
			existing, findErr := s.repo.SeriesFindUnique(brand.ID, seriesName)
			if findErr != nil || existing == nil {
				return model.CreateRacketLibraryResponse{}, err
			}
			series = existing
		}
	}

	exists, err := s.repo.LibraryFindDuplicate(brand.ID, series.ID, modelName, req.ReleaseYear)
	if err != nil {
		return model.CreateRacketLibraryResponse{}, err
	}
	if exists {
		label := modelName
		if req.ReleaseYear > 0 {
			label = fmt.Sprintf("%s（%d）", modelName, req.ReleaseYear)
		}
		return model.CreateRacketLibraryResponse{}, NewInvalidRequestError(fmt.Sprintf("型号 %s 已存在", label))
	}

	items := []model.RacketLibrary{{
		BrandID:       brand.ID,
		Brand:         brand.Name,
		SeriesID:      series.ID,
		Series:        series.Name,
		Model:         modelName,
		ReleaseYear:   req.ReleaseYear,
		Weight:        req.Weight,
		HeadSize:      req.HeadSize,
		StringPattern: stringPattern,
		FileID:        req.FileID,
		ImageURL:      req.ImageURL,
	}}
	if err := s.repo.CreateLibraryItems(items); err != nil {
		return model.CreateRacketLibraryResponse{}, err
	}

	responses := make([]model.RacketLibraryItemResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, model.NewRacketLibraryItemResponse(item))
	}
	return model.CreateRacketLibraryResponse{Created: len(responses), Items: responses}, nil
}

func (s *RacketService) MyRacketsForSession(userID int64) ([]model.RacketResponse, error) {
	return s.Selectable(userID)
}

func (s *RacketService) Stats(userID int64) (model.RacketStatsResponse, error) {
	count, racketCost, stringingCost, err := s.repo.Stats(userID)
	if err != nil {
		return model.RacketStatsResponse{}, err
	}
	totalCost := racketCost + stringingCost
	return model.RacketStatsResponse{
		RacketCount:       count,
		RacketCost:        racketCost,
		StringingCost:     stringingCost,
		TotalCost:         totalCost,
		RacketCostText:    fmt.Sprintf("%.2f", racketCost),
		StringingCostText: fmt.Sprintf("%.2f", stringingCost),
		TotalCostText:     fmt.Sprintf("%.2f", totalCost),
	}, nil
}

func (s *RacketService) List(userID int64, includeRetired bool) ([]model.RacketResponse, error) {
	rackets, err := s.repo.List(userID, includeRetired)
	if err != nil {
		return nil, err
	}
	return s.enrichRackets(userID, rackets, true)
}

func (s *RacketService) Selectable(userID int64) ([]model.RacketResponse, error) {
	rackets, err := s.repo.Selectable(userID)
	if err != nil {
		return nil, err
	}
	return s.enrichRackets(userID, rackets, false)
}

func (s *RacketService) Primary(userID int64) (*model.RacketResponse, error) {
	racket, err := s.repo.Primary(userID)
	if err != nil {
		return nil, err
	}
	if racket == nil {
		return nil, nil
	}
	responses, err := s.enrichRackets(userID, []model.Racket{*racket}, true)
	if err != nil {
		return nil, err
	}
	return &responses[0], nil
}

func (s *RacketService) Create(userID int64, req model.CreateRacketRequest) (model.RacketResponse, error) {
	if err := s.applyLibraryDefaults(0, &req.LibraryID, &req.Name, &req.Brand, &req.Model); err != nil {
		return model.RacketResponse{}, err
	}
	if req.Name == "" {
		return model.RacketResponse{}, ErrInvalidRequest
	}
	if err := s.checkUserInputTexts(userID, req.Name, req.Brand, req.Model); err != nil {
		return model.RacketResponse{}, err
	}

	purchaseDate, err := s.parseOptionalDate(req.PurchaseDate)
	if err != nil {
		return model.RacketResponse{}, ErrInvalidRequest
	}

	status := model.RacketStatusActive
	if req.Status != 0 {
		if req.Status != model.RacketStatusPrimary && req.Status != model.RacketStatusActive {
			return model.RacketResponse{}, ErrInvalidRequest
		}
		status = req.Status
	}

	racket := model.Racket{
		UserID:        userID,
		LibraryID:     req.LibraryID,
		Name:          req.Name,
		Brand:         req.Brand,
		Model:         req.Model,
		Status:        status,
		PurchaseDate:  purchaseDate,
		PurchasePrice: req.PurchasePrice,
	}
	if err := s.repo.Create(&racket); err != nil {
		return model.RacketResponse{}, err
	}
	if status == model.RacketStatusPrimary {
		if err := s.repo.SetPrimary(userID, racket.ID); err != nil {
			return model.RacketResponse{}, err
		}
		racket.Status = model.RacketStatusPrimary
	}

	responses, err := s.enrichRackets(userID, []model.Racket{racket}, false)
	if err != nil {
		return model.RacketResponse{}, err
	}
	return responses[0], nil
}

func (s *RacketService) Detail(userID, id int64) (model.RacketDetailResponse, error) {
	racket, err := s.repo.FindByID(userID, id)
	if err != nil {
		return model.RacketDetailResponse{}, err
	}
	if racket == nil {
		return model.RacketDetailResponse{}, ErrNotFound
	}

	responses, err := s.enrichRackets(userID, []model.Racket{*racket}, false)
	if err != nil {
		return model.RacketDetailResponse{}, err
	}

	records, err := s.repo.ListStringingRecords(userID, id)
	if err != nil {
		return model.RacketDetailResponse{}, err
	}
	var sessions []model.TennisSession
	if len(records) > 0 {
		sessions, err = s.repo.StringingUsageSessions(userID, records[len(records)-1], 0)
		if err != nil {
			return model.RacketDetailResponse{}, err
		}
	}

	history, currentSessions := stringingHistory(records, sessions)
	return model.RacketDetailResponse{
		Racket:                 responses[0],
		StringingRecords:       history,
		StringingUsageSessions: currentSessions,
	}, nil
}

// Both lists are newest first (higher ID first on ties). Each session belongs
// to the most recent stringing at or before its start time.
func stringingHistory(records []model.RacketStringingRecord, sessions []model.TennisSession) ([]model.StringingRecordWithUsage, []model.StringingUsageSession) {
	history := make([]model.StringingRecordWithUsage, len(records))
	current := make([]model.StringingUsageSession, 0)
	for i, record := range records {
		history[i].StringingRecordResponse = model.NewStringingRecordResponse(record)
		for len(sessions) > 0 && !sessions[0].Date.Before(record.StringDate) {
			history[i].UsageMinutes += sessions[0].DurationMinutes
			if i == 0 {
				current = append(current, stringingUsageSession(sessions[0]))
			}
			sessions = sessions[1:]
		}
	}
	return history, current
}

func (s *RacketService) Update(userID, id int64, req model.UpdateRacketRequest) (model.RacketResponse, error) {
	racket, err := s.repo.FindByID(userID, id)
	if err != nil {
		return model.RacketResponse{}, err
	}
	if racket == nil {
		return model.RacketResponse{}, ErrNotFound
	}

	if err := s.applyLibraryDefaults(racket.LibraryID, &req.LibraryID, &req.Name, &req.Brand, &req.Model); err != nil {
		return model.RacketResponse{}, err
	}
	if req.Name == "" {
		return model.RacketResponse{}, ErrInvalidRequest
	}
	if err := s.checkUserInputTexts(userID, req.Name, req.Brand, req.Model); err != nil {
		return model.RacketResponse{}, err
	}

	purchaseDate, err := s.parseOptionalDate(req.PurchaseDate)
	if err != nil {
		return model.RacketResponse{}, ErrInvalidRequest
	}

	racket.LibraryID = req.LibraryID
	racket.Name = req.Name
	racket.Brand = req.Brand
	racket.Model = req.Model
	racket.PurchaseDate = purchaseDate
	racket.PurchasePrice = req.PurchasePrice
	if req.Status >= model.RacketStatusPrimary && req.Status <= model.RacketStatusRetired {
		racket.Status = req.Status
	}

	if racket.Status == model.RacketStatusPrimary {
		if err := s.repo.Update(racket); err != nil {
			return model.RacketResponse{}, err
		}
		if err := s.repo.SetPrimary(userID, id); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return model.RacketResponse{}, ErrNotFound
			}
			return model.RacketResponse{}, err
		}
		racket.Status = model.RacketStatusPrimary
	} else if err := s.repo.Update(racket); err != nil {
		return model.RacketResponse{}, err
	}

	updated, err := s.repo.FindByID(userID, id)
	if err != nil {
		return model.RacketResponse{}, err
	}
	responses, err := s.enrichRackets(userID, []model.Racket{*updated}, false)
	if err != nil {
		return model.RacketResponse{}, err
	}
	return responses[0], nil
}

func (s *RacketService) SetPrimary(userID, id int64) (model.RacketResponse, error) {
	if err := s.repo.SetPrimary(userID, id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.RacketResponse{}, ErrNotFound
		}
		return model.RacketResponse{}, err
	}
	racket, err := s.repo.FindByID(userID, id)
	if err != nil {
		return model.RacketResponse{}, err
	}
	responses, err := s.enrichRackets(userID, []model.Racket{*racket}, false)
	if err != nil {
		return model.RacketResponse{}, err
	}
	return responses[0], nil
}

func (s *RacketService) Retire(userID, id int64) (model.RacketResponse, error) {
	ok, err := s.repo.Retire(userID, id)
	if err != nil {
		return model.RacketResponse{}, err
	}
	if !ok {
		return model.RacketResponse{}, ErrNotFound
	}
	racket, err := s.repo.FindByID(userID, id)
	if err != nil {
		return model.RacketResponse{}, err
	}
	responses, err := s.enrichRackets(userID, []model.Racket{*racket}, false)
	if err != nil {
		return model.RacketResponse{}, err
	}
	return responses[0], nil
}

func (s *RacketService) Delete(userID, id int64) error {
	deleted, err := s.repo.SoftDelete(userID, id)
	if err != nil {
		return err
	}
	if !deleted {
		return ErrNotFound
	}
	return nil
}

func (s *RacketService) CreateStringingRecord(userID, racketID int64, req model.CreateStringingRecordRequest) (model.StringingRecordResponse, error) {
	location, locationErr := normalizeStringingStore(req.StoreName, req.StoreLocation)
	if locationErr != nil {
		return model.StringingRecordResponse{}, locationErr
	}
	req.StoreName = model.TrimCourtText(req.StoreName)
	if req.Lines == nil || req.StringDate == "" {
		return model.StringingRecordResponse{}, ErrInvalidRequest
	}
	if err := s.checkUserInputTexts(userID, req.Lines.Main.CustomName, req.Lines.Cross.CustomName, req.Lines.Main.Color, req.Lines.Cross.Color, req.StoreName); err != nil {
		return model.StringingRecordResponse{}, err
	}
	if _, err := s.requireRacket(userID, racketID); err != nil {
		return model.StringingRecordResponse{}, err
	}
	stringDate, err := s.parseStringingDate(req.StringDate)
	if err != nil {
		return model.StringingRecordResponse{}, ErrInvalidRequest
	}
	lines, err := s.resolveStringingLines(*req.Lines, nil)
	if err != nil {
		return model.StringingRecordResponse{}, err
	}
	record := model.RacketStringingRecord{
		Lines:             lines,
		UserID:            userID,
		RacketID:          racketID,
		StringName:        "",
		StoreName:         req.StoreName,
		StoreColumns:      model.StoreColumnsFromLocation(location),
		VerticalTension:   req.VerticalTension,
		HorizontalTension: req.HorizontalTension,
		Cost:              req.Cost,
		StringDate:        stringDate,
	}
	if err := s.repo.CreateStringingRecord(&record); err != nil {
		return model.StringingRecordResponse{}, err
	}
	return model.NewStringingRecordResponse(record), nil
}

func (s *RacketService) UpdateStringingRecord(userID, racketID, recordID int64, req model.UpdateStringingRecordRequest) (model.StringingRecordResponse, error) {
	location, locationErr := normalizeStringingStore(req.StoreName, req.StoreLocation)
	if locationErr != nil {
		return model.StringingRecordResponse{}, locationErr
	}
	req.StoreName = model.TrimCourtText(req.StoreName)
	if req.Lines == nil || req.StringDate == "" {
		return model.StringingRecordResponse{}, ErrInvalidRequest
	}
	if err := s.checkUserInputTexts(userID, req.Lines.Main.CustomName, req.Lines.Cross.CustomName, req.Lines.Main.Color, req.Lines.Cross.Color, req.StoreName); err != nil {
		return model.StringingRecordResponse{}, err
	}
	if _, err := s.requireRacket(userID, racketID); err != nil {
		return model.StringingRecordResponse{}, err
	}
	record, err := s.repo.FindStringingRecordByID(userID, racketID, recordID)
	if err != nil {
		return model.StringingRecordResponse{}, err
	}
	if record == nil {
		return model.StringingRecordResponse{}, ErrNotFound
	}
	stringDate, err := s.parseStringingDate(req.StringDate)
	if err != nil {
		return model.StringingRecordResponse{}, ErrInvalidRequest
	}
	lines, err := s.resolveStringingLines(*req.Lines, record.Lines)
	if err != nil {
		return model.StringingRecordResponse{}, err
	}
	record.Lines = lines
	// Preserve the original historical text; new display is derived from snapshots.
	record.StoreName = req.StoreName
	record.StoreColumns = model.StoreColumnsFromLocation(location)
	record.VerticalTension = req.VerticalTension
	record.HorizontalTension = req.HorizontalTension
	record.Cost = req.Cost
	record.StringDate = stringDate
	if err := s.repo.UpdateStringingRecord(record); err != nil {
		return model.StringingRecordResponse{}, err
	}
	return model.NewStringingRecordResponse(*record), nil
}

func (s *RacketService) DeleteStringingRecord(userID, racketID, recordID int64) error {
	if _, err := s.requireRacket(userID, racketID); err != nil {
		return err
	}
	deleted, err := s.repo.SoftDeleteStringingRecord(userID, racketID, recordID)
	if err != nil {
		return err
	}
	if !deleted {
		return ErrNotFound
	}
	return nil
}

func (s *RacketService) checkUserInputTexts(userID int64, texts ...string) error {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return err
	}
	if user == nil {
		return ErrUnauthorized
	}
	return s.contentSecurity.CheckTexts(user.OpenID, texts...)
}

func (s *RacketService) requireRacket(userID, racketID int64) (*model.Racket, error) {
	racket, err := s.repo.FindByID(userID, racketID)
	if err != nil {
		return nil, err
	}
	if racket == nil {
		return nil, ErrNotFound
	}
	return racket, nil
}

func (s *RacketService) enrichRackets(userID int64, rackets []model.Racket, includeRecentUsage bool) ([]model.RacketResponse, error) {
	ids := make([]int64, 0, len(rackets))
	libraryIDs := make([]int64, 0, len(rackets))
	libraryIDSet := make(map[int64]struct{})
	for _, racket := range rackets {
		ids = append(ids, racket.ID)
		if racket.LibraryID > 0 {
			if _, ok := libraryIDSet[racket.LibraryID]; !ok {
				libraryIDSet[racket.LibraryID] = struct{}{}
				libraryIDs = append(libraryIDs, racket.LibraryID)
			}
		}
	}
	libraries, err := s.repo.LibraryFindByIDs(libraryIDs)
	if err != nil {
		return nil, err
	}
	latest, err := s.repo.LatestStringingRecords(userID, ids)
	if err != nil {
		return nil, err
	}
	usage, err := s.repo.UsageStats(userID, ids)
	if err != nil {
		return nil, err
	}
	afterStringingUsage, err := s.repo.UsageStatsSince(userID, latest)
	if err != nil {
		return nil, err
	}

	responses := make([]model.RacketResponse, 0, len(rackets))
	for _, racket := range rackets {
		if library, ok := libraries[racket.LibraryID]; ok {
			racket.ReleaseYear = library.ReleaseYear
			racket.Weight = library.Weight
			racket.HeadSize = library.HeadSize
			racket.StringPattern = library.StringPattern
			racket.FileID = library.FileID
		}
		if record, ok := latest[racket.ID]; ok {
			racket.StringName = model.StringingDisplayName(record)
			racket.StoreName = record.StoreName
			racket.VerticalTension = record.VerticalTension
			racket.HorizontalTension = record.HorizontalTension
			racket.LastStringDate = record.StringDate.Format("2006-01-02")
			racket.LastStringCost = &record.Cost
			latestRecord := model.NewStringingRecordResponse(record)
			racket.LatestStringingRecord = &latestRecord
		}
		stats := usage[racket.ID]
		racket.UsageCount = stats.Count
		racket.UsageMinutes = stats.Minutes
		racket.UsageHours = stats.Hours
		racket.TotalMinutes = stats.Minutes
		racket.TotalHours = stats.Hours
		if stats, ok := afterStringingUsage[racket.ID]; ok {
			racket.AfterStringingUsageCount = stats.Count
			racket.AfterStringingUsageMinutes = stats.Minutes
			racket.AfterStringingUsageHours = stats.Hours
		}
		if record, ok := latest[racket.ID]; ok {
			health := s.calculateStringHealth(record.StringDate, racket.AfterStringingUsageMinutes)
			racket.StringHealth = &health
		}
		response := model.NewRacketResponse(racket)
		if record, ok := latest[racket.ID]; includeRecentUsage && ok && racket.AfterStringingUsageCount > 0 {
			const recentUsageDayLimit = 12
			sessions, err := s.repo.StringingUsageSessions(userID, record, recentUsageDayLimit)
			if err != nil {
				return nil, fmt.Errorf("list recent stringing usage for racket %d: %w", racket.ID, err)
			}
			response.RecentStringingUsage = make([]model.StringingUsageSession, 0, len(sessions))
			for i := len(sessions) - 1; i >= 0; i-- {
				response.RecentStringingUsage = append(response.RecentStringingUsage, stringingUsageSession(sessions[i]))
			}
		}
		responses = append(responses, response)
	}
	return responses, nil
}

func stringingUsageSession(session model.TennisSession) model.StringingUsageSession {
	return model.StringingUsageSession{
		ID:              session.ID,
		Date:            session.Date.Format("2006-01-02 15:04"),
		DurationMinutes: session.DurationMinutes,
	}
}

func (s *RacketService) calculateStringHealth(stringDate time.Time, afterStringingUsageMinutes int) model.StringHealthResponse {
	return calculateStringHealthAt(time.Now().In(s.loc), stringDate, afterStringingUsageMinutes, s.loc, s.stringHealth)
}

func calculateStringHealthAt(now, stringDate time.Time, afterStringingUsageMinutes int, loc *time.Location, health *config.PolyesterStringHealthResolver) model.StringHealthResponse {
	now = now.In(loc)
	stringedAt := stringDate.In(loc)
	daysSinceStringing := 0
	if now.After(stringedAt) {
		startDay := time.Date(stringedAt.Year(), stringedAt.Month(), stringedAt.Day(), 0, 0, 0, 0, loc)
		nowDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
		daysSinceStringing = int(nowDay.Sub(startDay).Hours() / 24)
	}

	hoursPlayed := float64(afterStringingUsageMinutes) / 60
	effectiveWear := hoursPlayed + float64(daysSinceStringing)*health.RestWearPerDay()
	standardLifeHours := health.StandardLifeHours()
	score := math.Max(0, 100*(1-effectiveWear/standardLifeHours))
	remainingHours := int(math.Round(math.Max(0, standardLifeHours-effectiveWear)))

	state := health.State(score)
	return model.StringHealthResponse{
		State:          state.Key,
		Display:        health.RenderDisplay(state.Display, remainingHours),
		Score:          score,
		RemainingHours: remainingHours,
	}
}

func (s *RacketService) applyLibraryDefaults(existingLibraryID int64, libraryID *int64, name *string, brand *string, racketModel *string) error {
	if libraryID == nil || *libraryID == 0 {
		return nil
	}
	item, err := s.repo.LibraryFindByID(*libraryID)
	if err != nil {
		return err
	}
	if item == nil {
		return ErrInvalidRequest
	}
	if *brand == "" {
		*brand = item.Brand
	}
	if *racketModel == "" {
		*racketModel = item.Model
	}
	if *name == "" {
		*name = item.Brand + " " + item.Model
	}
	return nil
}

func (s *RacketService) parseStringingDate(value string) (time.Time, error) {
	layouts := []string{"2006-01-02 15:04", "2006-01-02"}
	for _, layout := range layouts {
		parsed, err := time.ParseInLocation(layout, value, s.loc)
		if err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, ErrInvalidRequest
}

func (s *RacketService) parseOptionalDate(value string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}
	parsed, err := time.ParseInLocation("2006-01-02", value, s.loc)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}

package application

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/wyw14/cry024/internal/domain"
)

type DiscoveryService struct {
	repo Repository
}

func NewDiscoveryService(repo Repository) *DiscoveryService {
	return &DiscoveryService{repo: repo}
}

func (s *DiscoveryService) Search(ctx context.Context, actorID, serviceDeskID string, filter SearchFilter) ([]domain.ServiceApplication, error) {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return nil, err
	}
	member, memberErr := s.repo.Membership(ctx, serviceDeskID, actorID)
	if memberErr != nil {
		member = domain.Membership{}
	}
	serviceApplications, err := s.repo.ListServiceApplications(ctx, serviceDeskID)
	if err != nil {
		return nil, err
	}
	query := strings.ToLower(strings.TrimSpace(filter.Query))
	visible := make([]domain.ServiceApplication, 0, len(serviceApplications))
	for _, serviceApplication := range serviceApplications {
		if !domain.CanViewServiceApplication(actor, serviceApplication, &member) {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(serviceApplication.Title+" "+serviceApplication.Body), query) {
			continue
		}
		if filter.AuthorID != "" && serviceApplication.CreatorID != filter.AuthorID {
			continue
		}
		if filter.Status != "" && serviceApplication.Status != filter.Status {
			continue
		}
		if filter.From != nil && serviceApplication.CreatedAt.Before(*filter.From) {
			continue
		}
		if filter.To != nil && serviceApplication.CreatedAt.After(*filter.To) {
			continue
		}
		if len(filter.Tags) > 0 && !containsAll(serviceApplication.Tags, filter.Tags) {
			continue
		}
		visible = append(visible, serviceApplication)
	}
	sort.SliceStable(visible, func(i, j int) bool {
		if filter.Sort == "priority" {
			return visible[i].Priority > visible[j].Priority
		}
		return visible[i].UpdatedAt.After(visible[j].UpdatedAt)
	})
	page, size := filter.Page, filter.PageSize
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}
	start := (page - 1) * size
	if start >= len(visible) {
		return []domain.ServiceApplication{}, nil
	}
	end := start + size
	if end > len(visible) {
		end = len(visible)
	}
	return visible[start:end], nil
}

func (s *DiscoveryService) RecentActivity(ctx context.Context, actorID, serviceDeskID string) ([]domain.Activity, error) {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return nil, err
	}
	member, memberErr := s.repo.Membership(ctx, serviceDeskID, actorID)
	if memberErr != nil {
		member = domain.Membership{}
	}
	items, err := s.repo.ListActivities(ctx, serviceDeskID)
	if err != nil {
		return nil, err
	}
	visible := make([]domain.Activity, 0, len(items))
	for _, item := range items {
		if item.ServiceApplicationID == "" {
			visible = append(visible, item)
			continue
		}
		serviceApplication, err := s.repo.ServiceApplicationByID(ctx, item.ServiceApplicationID)
		if err != nil {
			continue
		}
		if !domain.CanViewServiceApplication(actor, serviceApplication, &member) {
			continue
		}
		visible = append(visible, item)
	}
	return visible, nil
}

func (s *DiscoveryService) ServiceDeskStats(ctx context.Context, actorID, serviceDeskID string, now time.Time) (domain.Stats, error) {
	serviceApplications, err := s.Search(ctx, actorID, serviceDeskID, SearchFilter{Page: 1, PageSize: 100})
	if err != nil {
		return domain.Stats{}, err
	}
	stats := domain.Stats{Recent30Days: map[string]int{}, VisibleServiceApplications: len(serviceApplications)}
	for _, serviceApplication := range serviceApplications {
		if serviceApplication.Status == domain.ServiceApplicationPublished {
			stats.Published++
		}
		if serviceApplication.CreatedAt.After(now.AddDate(0, 0, -30)) {
			stats.Recent30Days[serviceApplication.CreatedAt.Format("2006-01-02")]++
		}
		comments, err := s.repo.ListComments(ctx, serviceApplication.ID)
		if err == nil {
			stats.Comments += len(comments)
		}
	}
	return stats, nil
}

func containsAll(have, want []string) bool {
	set := make(map[string]struct{}, len(have))
	for _, item := range have {
		set[strings.ToLower(item)] = struct{}{}
	}
	for _, item := range want {
		if _, ok := set[strings.ToLower(item)]; !ok {
			return false
		}
	}
	return true
}

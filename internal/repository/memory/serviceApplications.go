package memory

import (
	"context"
	"sort"

	"github.com/wyw14/cry024/internal/domain"
)

func (s *Store) CreateServiceApplication(ctx context.Context, serviceApplication domain.ServiceApplication) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.serviceApplications[serviceApplication.ID]; exists {
		return domain.ErrConflict
	}
	s.serviceApplications[serviceApplication.ID] = cloneServiceApplication(serviceApplication)
	return nil
}

func (s *Store) UpdateServiceApplication(ctx context.Context, serviceApplication domain.ServiceApplication) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.serviceApplications[serviceApplication.ID]; !exists {
		return domain.ErrNotFound
	}
	s.serviceApplications[serviceApplication.ID] = cloneServiceApplication(serviceApplication)
	return nil
}

func (s *Store) ServiceApplicationByID(ctx context.Context, id string) (domain.ServiceApplication, error) {
	if err := checkContext(ctx); err != nil {
		return domain.ServiceApplication{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	serviceApplication, ok := s.serviceApplications[id]
	if !ok {
		return domain.ServiceApplication{}, domain.ErrNotFound
	}
	return cloneServiceApplication(serviceApplication), nil
}

func (s *Store) ListServiceApplications(ctx context.Context, serviceDeskID string) ([]domain.ServiceApplication, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.ServiceApplication, 0, len(s.serviceApplications))
	for _, serviceApplication := range s.serviceApplications {
		if serviceApplication.ServiceDeskID == serviceDeskID && serviceApplication.DeletedAt == nil {
			items = append(items, cloneServiceApplication(serviceApplication))
		}
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].UpdatedAt.After(items[j].UpdatedAt) })
	return items, nil
}

func (s *Store) CreateComment(ctx context.Context, comment domain.Comment) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.serviceApplications[comment.ServiceApplicationID]; !exists {
		return domain.ErrNotFound
	}
	comment.Mentions = append([]string(nil), comment.Mentions...)
	s.comments[comment.ServiceApplicationID] = append(s.comments[comment.ServiceApplicationID], comment)
	return nil
}

func (s *Store) ListComments(ctx context.Context, serviceApplicationID string) ([]domain.Comment, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := append([]domain.Comment(nil), s.comments[serviceApplicationID]...)
	for i := range items {
		items[i].Mentions = append([]string(nil), items[i].Mentions...)
	}
	return items, nil
}

func (s *Store) AppendActivity(ctx context.Context, activity domain.Activity) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.activities[activity.ServiceDeskID] = append(s.activities[activity.ServiceDeskID], activity)
	return nil
}

func (s *Store) ListActivities(ctx context.Context, serviceDeskID string) ([]domain.Activity, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.Activity(nil), s.activities[serviceDeskID]...), nil
}

func (s *Store) AppendAudit(ctx context.Context, audit domain.AuditEvent) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.audits = append(s.audits, audit)
	return nil
}

func (s *Store) ListAudits(ctx context.Context) ([]domain.AuditEvent, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.AuditEvent(nil), s.audits...), nil
}

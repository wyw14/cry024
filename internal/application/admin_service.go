package application

import (
	"context"
	"time"

	"github.com/wyw14/cry024/internal/domain"
)

type AdminService struct {
	repo  Repository
	clock Clock
	ids   IDGenerator
}

func NewAdminService(repo Repository, clock Clock, ids IDGenerator) *AdminService {
	return &AdminService{repo: repo, clock: clock, ids: ids}
}

func (s *AdminService) SetUserStatus(ctx context.Context, actorID, userID string, status domain.UserStatus, meta RequestMeta) error {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil || actor.Role != domain.PlatformAdmin {
		return domain.ErrForbidden
	}
	user, err := s.repo.UserByID(ctx, userID)
	if err != nil {
		return err
	}
	user.Status = status
	user.UpdatedAt = s.clock.Now()
	if err := s.repo.UpdateUser(ctx, user); err != nil {
		return err
	}
	return s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, Action: "user.status", TargetType: "user", TargetID: userID, Metadata: map[string]any{"status": status}, RequestID: meta.RequestID, CreatedAt: s.clock.Now()})
}

func (s *AdminService) PlatformStats(ctx context.Context, actorID string, now time.Time) (domain.Stats, error) {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil || actor.Role != domain.PlatformAdmin {
		return domain.Stats{}, domain.ErrForbidden
	}
	users, err := s.repo.ListUsers(ctx)
	if err != nil {
		return domain.Stats{}, err
	}
	serviceDesks, err := s.repo.ListServiceDesks(ctx)
	if err != nil {
		return domain.Stats{}, err
	}
	stats := domain.Stats{Users: len(users), ServiceDesks: len(serviceDesks), Recent30Days: map[string]int{}}
	for _, ws := range serviceDesks {
		serviceApplications, err := s.repo.ListServiceApplications(ctx, ws.ID)
		if err != nil {
			continue
		}
		for _, serviceApplication := range serviceApplications {
			if serviceApplication.Visibility == domain.VisibilityPrivate || serviceApplication.DeletedAt != nil {
				stats.PrivateHidden++
				continue
			}
			stats.VisibleServiceApplications++
			if serviceApplication.Status == domain.ServiceApplicationPublished {
				stats.Published++
			}
			if serviceApplication.CreatedAt.After(now.AddDate(0, 0, -30)) {
				stats.Recent30Days[serviceApplication.CreatedAt.Format("2006-01-02")]++
			}
			comments, _ := s.repo.ListComments(ctx, serviceApplication.ID)
			stats.Comments += len(comments)
		}
	}
	return stats, nil
}

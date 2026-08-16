package application

import (
	"context"
	"strings"

	"github.com/wyw14/cry024/internal/domain"
)

type ServiceApplicationService struct {
	repo  Repository
	clock Clock
	ids   IDGenerator
}

type CreateServiceApplicationInput struct {
	ServiceDeskID string
	Title       string
	Body        string
	Type        string
	Visibility  domain.ServiceApplicationVisibility
	Priority    int
	Tags        []string
	AssigneeID  string
}

func NewServiceApplicationService(repo Repository, clock Clock, ids IDGenerator) *ServiceApplicationService {
	return &ServiceApplicationService{repo: repo, clock: clock, ids: ids}
}

func (s *ServiceApplicationService) Create(ctx context.Context, actorID, idempotencyKey string, in CreateServiceApplicationInput, meta RequestMeta) (domain.ServiceApplication, error) {
	member, err := s.repo.Membership(ctx, in.ServiceDeskID, actorID)
	if err != nil || member.Status != domain.MembershipActive || member.Role == domain.RoleVisitor {
		return domain.ServiceApplication{}, domain.ErrForbidden
	}
	if strings.TrimSpace(in.Title) == "" || idempotencyKey == "" {
		return domain.ServiceApplication{}, domain.ErrInvalidTransition
	}
	scope := domain.IdempotencyScope(in.ServiceDeskID, actorID, "serviceApplication.create", idempotencyKey)
	serviceApplicationID, err := s.repo.DoIdempotent(ctx, scope, func() (string, error) {
		now := s.clock.Now()
		serviceApplication := domain.ServiceApplication{ID: s.ids.New(), ServiceDeskID: in.ServiceDeskID, Title: strings.TrimSpace(in.Title), Body: in.Body, Type: in.Type, Visibility: in.Visibility, Status: domain.ServiceApplicationDraft, Priority: in.Priority, Tags: append([]string(nil), in.Tags...), CreatorID: actorID, AssigneeID: in.AssigneeID, CreatedAt: now, UpdatedAt: now}
		if err := s.repo.CreateServiceApplication(ctx, serviceApplication); err != nil {
			return "", err
		}
		if err := s.repo.AppendActivity(ctx, domain.Activity{ID: s.ids.New(), ServiceDeskID: in.ServiceDeskID, ActorID: actorID, ServiceApplicationID: serviceApplication.ID, Kind: "serviceApplication.created", CreatedAt: now}); err != nil {
			return "", err
		}
		_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, ServiceDeskID: in.ServiceDeskID, Action: "serviceApplication.create", TargetType: "serviceApplication", TargetID: serviceApplication.ID, RequestID: meta.RequestID, CreatedAt: now})
		return serviceApplication.ID, nil
	})
	if err != nil {
		return domain.ServiceApplication{}, err
	}
	return s.repo.ServiceApplicationByID(ctx, serviceApplicationID)
}

func (s *ServiceApplicationService) Transition(ctx context.Context, actorID, serviceApplicationID string, to domain.ServiceApplicationStatus, meta RequestMeta) (domain.ServiceApplication, error) {
	serviceApplication, err := s.repo.ServiceApplicationByID(ctx, serviceApplicationID)
	if err != nil {
		return domain.ServiceApplication{}, err
	}
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return domain.ServiceApplication{}, err
	}
	member, _ := s.repo.Membership(ctx, serviceApplication.ServiceDeskID, actorID)
	if !domain.CanEditServiceApplication(actor, serviceApplication, &member) || !serviceApplication.CanTransition(to) {
		return domain.ServiceApplication{}, domain.ErrForbidden
	}
	serviceApplication.Status = to
	serviceApplication.UpdatedAt = s.clock.Now()
	if err := s.repo.UpdateServiceApplication(ctx, serviceApplication); err != nil {
		return domain.ServiceApplication{}, err
	}
	_ = s.repo.AppendActivity(ctx, domain.Activity{ID: s.ids.New(), ServiceDeskID: serviceApplication.ServiceDeskID, ActorID: actorID, ServiceApplicationID: serviceApplication.ID, Kind: "serviceApplication." + string(to), CreatedAt: serviceApplication.UpdatedAt})
	_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, ServiceDeskID: serviceApplication.ServiceDeskID, Action: "serviceApplication.transition", TargetType: "serviceApplication", TargetID: serviceApplication.ID, Metadata: map[string]any{"status": to}, RequestID: meta.RequestID, CreatedAt: serviceApplication.UpdatedAt})
	return serviceApplication, nil
}

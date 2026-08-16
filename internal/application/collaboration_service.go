package application

import (
	"context"
	"strings"

	"github.com/wyw14/cry024/internal/domain"
)

type CollaborationService struct {
	repo  Repository
	clock Clock
	ids   IDGenerator
}

func NewCollaborationService(repo Repository, clock Clock, ids IDGenerator) *CollaborationService {
	return &CollaborationService{repo: repo, clock: clock, ids: ids}
}

func (s *CollaborationService) Comment(ctx context.Context, actorID, serviceApplicationID, body string, mentions []string, meta RequestMeta) (domain.Comment, error) {
	serviceApplication, err := s.repo.ServiceApplicationByID(ctx, serviceApplicationID)
	if err != nil {
		return domain.Comment{}, err
	}
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return domain.Comment{}, err
	}
	member, _ := s.repo.Membership(ctx, serviceApplication.ServiceDeskID, actorID)
	if !domain.CanViewServiceApplication(actor, serviceApplication, &member) || strings.TrimSpace(body) == "" {
		return domain.Comment{}, domain.ErrForbidden
	}
	now := s.clock.Now()
	comment := domain.Comment{ID: s.ids.New(), ServiceApplicationID: serviceApplicationID, AuthorID: actorID, Body: strings.TrimSpace(body), Mentions: append([]string(nil), mentions...), CreatedAt: now}
	if err := s.repo.CreateComment(ctx, comment); err != nil {
		return domain.Comment{}, err
	}
	_ = s.repo.AppendActivity(ctx, domain.Activity{ID: s.ids.New(), ServiceDeskID: serviceApplication.ServiceDeskID, ActorID: actorID, ServiceApplicationID: serviceApplication.ID, Kind: "comment.created", CreatedAt: now})
	_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, ServiceDeskID: serviceApplication.ServiceDeskID, Action: "comment.create", TargetType: "comment", TargetID: comment.ID, RequestID: meta.RequestID, CreatedAt: now})
	return comment, nil
}

func (s *CollaborationService) Comments(ctx context.Context, actorID, serviceApplicationID string) ([]domain.Comment, error) {
	serviceApplication, err := s.repo.ServiceApplicationByID(ctx, serviceApplicationID)
	if err != nil {
		return nil, err
	}
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return nil, err
	}
	member, _ := s.repo.Membership(ctx, serviceApplication.ServiceDeskID, actorID)
	if !domain.CanViewServiceApplication(actor, serviceApplication, &member) {
		return nil, domain.ErrForbidden
	}
	return s.repo.ListComments(ctx, serviceApplicationID)
}

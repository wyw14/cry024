package application

import (
	"context"
	"strings"
	"time"

	"github.com/wyw14/cry024/internal/domain"
)

type ServiceDeskService struct {
	repo  Repository
	clock Clock
	ids   IDGenerator
}

func NewServiceDeskService(repo Repository, clock Clock, ids IDGenerator) *ServiceDeskService {
	return &ServiceDeskService{repo: repo, clock: clock, ids: ids}
}

func (s *ServiceDeskService) Create(ctx context.Context, actorID, name string, meta RequestMeta) (domain.ServiceDesk, error) {
	if strings.TrimSpace(name) == "" {
		return domain.ServiceDesk{}, domain.ErrInvalidTransition
	}
	now := s.clock.Now()
	ws := domain.ServiceDesk{ID: s.ids.New(), Name: strings.TrimSpace(name), OwnerID: actorID, CreatedAt: now, UpdatedAt: now}
	if err := s.repo.CreateServiceDesk(ctx, ws); err != nil {
		return domain.ServiceDesk{}, err
	}
	if err := s.repo.UpsertMembership(ctx, domain.Membership{ServiceDeskID: ws.ID, UserID: actorID, Role: domain.RoleOwner, Status: domain.MembershipActive, JoinedAt: now}); err != nil {
		return domain.ServiceDesk{}, err
	}
	_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, ServiceDeskID: ws.ID, Action: "serviceDesk.create", TargetType: "serviceDesk", TargetID: ws.ID, RequestID: meta.RequestID, CreatedAt: now})
	return ws, nil
}

func (s *ServiceDeskService) Invite(ctx context.Context, actorID, serviceDeskID, email string, role domain.ServiceDeskRole, meta RequestMeta) (domain.Invitation, error) {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return domain.Invitation{}, err
	}
	member, memberErr := s.repo.Membership(ctx, serviceDeskID, actorID)
	if memberErr != nil {
		member = domain.Membership{}
	}
	if !domain.CanManageServiceDesk(actor, &member) || role == domain.RoleOwner {
		return domain.Invitation{}, domain.ErrForbidden
	}
	now := s.clock.Now()
	invite := domain.Invitation{ID: s.ids.New(), ServiceDeskID: serviceDeskID, Email: strings.ToLower(strings.TrimSpace(email)), Role: role, InvitedBy: actorID, Status: domain.InvitationPending, ExpiresAt: now.Add(72 * time.Hour), CreatedAt: now}
	if err := s.repo.CreateInvitation(ctx, invite); err != nil {
		return domain.Invitation{}, err
	}
	if err := s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, ServiceDeskID: serviceDeskID, Action: "member.invite", TargetType: "invitation", TargetID: invite.ID, RequestID: meta.RequestID, CreatedAt: now}); err != nil {
		return domain.Invitation{}, err
	}
	return invite, nil
}

func (s *ServiceDeskService) AcceptInvitation(ctx context.Context, actorID, invitationID string) error {
	invite, err := s.repo.InvitationByID(ctx, invitationID)
	if err != nil {
		return err
	}
	user, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return err
	}
	now := s.clock.Now()
	if invite.Status != domain.InvitationPending || !now.Before(invite.ExpiresAt) || !strings.EqualFold(invite.Email, user.Email) {
		return domain.ErrInvalidTransition
	}
	invite.Status = domain.InvitationAccepted
	if err := s.repo.UpdateInvitation(ctx, invite); err != nil {
		return err
	}
	return s.repo.UpsertMembership(ctx, domain.Membership{ServiceDeskID: invite.ServiceDeskID, UserID: actorID, Role: invite.Role, Status: domain.MembershipActive, JoinedAt: now})
}

func (s *ServiceDeskService) TransferOwnership(ctx context.Context, actorID, serviceDeskID, targetID string, meta RequestMeta) error {
	owner, err := s.repo.Membership(ctx, serviceDeskID, actorID)
	if err != nil {
		return err
	}
	target, err := s.repo.Membership(ctx, serviceDeskID, targetID)
	if err != nil {
		return err
	}
	if err := domain.ValidateTransfer(owner, target); err != nil {
		return err
	}
	serviceDesk, err := s.repo.ServiceDeskByID(ctx, serviceDeskID)
	if err != nil {
		return err
	}
	serviceDesk.OwnerID = targetID
	serviceDesk.UpdatedAt = s.clock.Now()
	if err := s.repo.UpdateServiceDesk(ctx, serviceDesk); err != nil {
		return err
	}
	owner.Role = domain.RoleAdmin
	if err := s.repo.UpsertMembership(ctx, owner); err != nil {
		return err
	}
	target.Role = domain.RoleOwner
	if err := s.repo.UpsertMembership(ctx, target); err != nil {
		return err
	}
	now := s.clock.Now()
	return s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, ServiceDeskID: serviceDeskID, Action: "ownership.transfer", TargetType: "user", TargetID: targetID, RequestID: meta.RequestID, CreatedAt: now})
}

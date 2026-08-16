package memory

import (
	"context"
	"errors"

	"github.com/wyw14/cry024/internal/domain"
)

func (s *Store) CreateServiceDesk(ctx context.Context, ws domain.ServiceDesk) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.serviceDesks[ws.ID]; exists {
		return domain.ErrConflict
	}
	s.serviceDesks[ws.ID] = ws
	return nil
}

func (s *Store) UpdateServiceDesk(ctx context.Context, ws domain.ServiceDesk) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.serviceDesks[ws.ID]; !exists {
		return domain.ErrNotFound
	}
	s.serviceDesks[ws.ID] = ws
	return nil
}

func (s *Store) ServiceDeskByID(ctx context.Context, id string) (domain.ServiceDesk, error) {
	if err := checkContext(ctx); err != nil {
		return domain.ServiceDesk{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	ws, ok := s.serviceDesks[id]
	if !ok {
		return domain.ServiceDesk{}, domain.ErrNotFound
	}
	return ws, nil
}

func (s *Store) ListServiceDesks(ctx context.Context) ([]domain.ServiceDesk, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.ServiceDesk, 0, len(s.serviceDesks))
	for _, ws := range s.serviceDesks {
		items = append(items, ws)
	}
	return items, nil
}

func (s *Store) UpsertMembership(ctx context.Context, member domain.Membership) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.faultMu.RLock()
	fail := s.failOwnershipChange
	s.faultMu.RUnlock()
	if fail && member.Role == domain.RoleOwner {
		return errors.New("simulated membership update failure")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.members[member.ServiceDeskID] == nil {
		s.members[member.ServiceDeskID] = map[string]domain.Membership{}
	}
	s.members[member.ServiceDeskID][member.UserID] = member
	return nil
}

func (s *Store) Membership(ctx context.Context, serviceDeskID, userID string) (domain.Membership, error) {
	if err := checkContext(ctx); err != nil {
		return domain.Membership{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	member, ok := s.members[serviceDeskID][userID]
	if !ok {
		return domain.Membership{}, domain.ErrNotFound
	}
	return member, nil
}

func (s *Store) ListMemberships(ctx context.Context, serviceDeskID string) ([]domain.Membership, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.Membership, 0, len(s.members[serviceDeskID]))
	for _, member := range s.members[serviceDeskID] {
		items = append(items, member)
	}
	return items, nil
}

func (s *Store) TransferOwnership(ctx context.Context, serviceDeskID, fromID, toID string) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.faultMu.RLock()
	fail := s.failOwnershipChange
	s.faultMu.RUnlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	ws, ok := s.serviceDesks[serviceDeskID]
	if !ok {
		return domain.ErrNotFound
	}
	from, fromOK := s.members[serviceDeskID][fromID]
	to, toOK := s.members[serviceDeskID][toID]
	if !fromOK || !toOK || ws.OwnerID != fromID {
		return domain.ErrInvalidTransition
	}
	ws.OwnerID = toID
	s.serviceDesks[serviceDeskID] = ws
	if fail {
		return errors.New("simulated transaction failure")
	}
	from.Role = domain.RoleAdmin
	to.Role = domain.RoleOwner
	s.members[serviceDeskID][fromID] = from
	s.members[serviceDeskID][toID] = to
	return nil
}

func (s *Store) CreateInvitation(ctx context.Context, invite domain.Invitation) error {
	if err := s.wait(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.invites[invite.ID]; exists {
		return domain.ErrConflict
	}
	s.invites[invite.ID] = invite
	return nil
}

func (s *Store) InvitationByID(ctx context.Context, id string) (domain.Invitation, error) {
	if err := checkContext(ctx); err != nil {
		return domain.Invitation{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	invite, ok := s.invites[id]
	if !ok {
		return domain.Invitation{}, domain.ErrNotFound
	}
	return invite, nil
}

func (s *Store) UpdateInvitation(ctx context.Context, invite domain.Invitation) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.invites[invite.ID]; !exists {
		return domain.ErrNotFound
	}
	s.invites[invite.ID] = invite
	return nil
}

func (s *Store) ListInvitations(ctx context.Context, serviceDeskID string) ([]domain.Invitation, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := []domain.Invitation{}
	for _, invite := range s.invites {
		if invite.ServiceDeskID == serviceDeskID {
			items = append(items, invite)
		}
	}
	return items, nil
}

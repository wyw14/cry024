package mysql

import (
	"context"
	"errors"
	"time"

	"github.com/wyw14/cry024/internal/domain"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func mapError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.ErrNotFound
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return domain.ErrConflict
	}
	return err
}

func userFromModel(m UserModel) domain.User {
	return domain.User{ID: m.ID, Email: m.Email, PasswordHash: m.PasswordHash, DisplayName: m.DisplayName, AvatarURL: m.AvatarURL, Role: domain.PlatformRole(m.Role), Status: domain.UserStatus(m.Status), CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt}
}

func userModel(u domain.User) UserModel {
	return UserModel{ID: u.ID, Email: u.Email, PasswordHash: u.PasswordHash, DisplayName: u.DisplayName, AvatarURL: u.AvatarURL, Role: string(u.Role), Status: string(u.Status), CreatedAt: u.CreatedAt, UpdatedAt: u.UpdatedAt}
}

func (r *Repository) CreateUser(ctx context.Context, u domain.User) error {
	return mapError(r.db.WithContext(ctx).Create(&[]UserModel{userModel(u)}).Error)
}

func (r *Repository) UpdateUser(ctx context.Context, u domain.User) error {
	result := r.db.WithContext(ctx).Model(&UserModel{}).Where("id = ?", u.ID).Updates(userModel(u))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *Repository) UserByID(ctx context.Context, id string) (domain.User, error) {
	var m UserModel
	err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error
	return userFromModel(m), mapError(err)
}

func (r *Repository) UserByEmail(ctx context.Context, email string) (domain.User, error) {
	var m UserModel
	err := r.db.WithContext(ctx).First(&m, "lower(email) = lower(?)", email).Error
	return userFromModel(m), mapError(err)
}

func (r *Repository) ListUsers(ctx context.Context) ([]domain.User, error) {
	var models []UserModel
	if err := r.db.WithContext(ctx).Order("created_at").Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]domain.User, len(models))
	for i, m := range models {
		items[i] = userFromModel(m)
	}
	return items, nil
}

func serviceDeskFromModel(m ServiceDeskModel) domain.ServiceDesk {
	return domain.ServiceDesk{ID: m.ID, Name: m.Name, OwnerID: m.OwnerID, CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt}
}

func serviceDeskModel(w domain.ServiceDesk) ServiceDeskModel {
	return ServiceDeskModel{ID: w.ID, Name: w.Name, OwnerID: w.OwnerID, CreatedAt: w.CreatedAt, UpdatedAt: w.UpdatedAt}
}

func (r *Repository) CreateServiceDesk(ctx context.Context, w domain.ServiceDesk) error {
	return mapError(r.db.WithContext(ctx).Create(&[]ServiceDeskModel{serviceDeskModel(w)}).Error)
}

func (r *Repository) UpdateServiceDesk(ctx context.Context, w domain.ServiceDesk) error {
	result := r.db.WithContext(ctx).Model(&ServiceDeskModel{}).Where("id = ?", w.ID).Updates(serviceDeskModel(w))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *Repository) ServiceDeskByID(ctx context.Context, id string) (domain.ServiceDesk, error) {
	var m ServiceDeskModel
	err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error
	return serviceDeskFromModel(m), mapError(err)
}

func (r *Repository) ListServiceDesks(ctx context.Context) ([]domain.ServiceDesk, error) {
	var models []ServiceDeskModel
	if err := r.db.WithContext(ctx).Order("created_at").Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]domain.ServiceDesk, len(models))
	for i, m := range models {
		items[i] = serviceDeskFromModel(m)
	}
	return items, nil
}

func membershipFromModel(m MembershipModel) domain.Membership {
	return domain.Membership{ServiceDeskID: m.ServiceDeskID, UserID: m.UserID, Role: domain.ServiceDeskRole(m.Role), Status: domain.MembershipStatus(m.Status), JoinedAt: m.JoinedAt}
}

func membershipModel(m domain.Membership) MembershipModel {
	return MembershipModel{ServiceDeskID: m.ServiceDeskID, UserID: m.UserID, Role: string(m.Role), Status: string(m.Status), JoinedAt: m.JoinedAt}
}

func (r *Repository) UpsertMembership(ctx context.Context, m domain.Membership) error {
	model := membershipModel(m)
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "serviceDesk_id"}, {Name: "user_id"}}, DoUpdates: clause.AssignmentColumns([]string{"role", "status", "joined_at"})}).Create(&model).Error
}

func (r *Repository) Membership(ctx context.Context, serviceDeskID, userID string) (domain.Membership, error) {
	var m MembershipModel
	err := r.db.WithContext(ctx).First(&m, "serviceDesk_id = ? AND user_id = ?", serviceDeskID, userID).Error
	return membershipFromModel(m), mapError(err)
}

func (r *Repository) ListMemberships(ctx context.Context, serviceDeskID string) ([]domain.Membership, error) {
	var models []MembershipModel
	if err := r.db.WithContext(ctx).Where("serviceDesk_id = ?", serviceDeskID).Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]domain.Membership, len(models))
	for i, m := range models {
		items[i] = membershipFromModel(m)
	}
	return items, nil
}

func (r *Repository) TransferOwnership(ctx context.Context, serviceDeskID, fromID, toID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var ws ServiceDeskModel
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&ws, "id = ?", serviceDeskID).Error; err != nil {
			return mapError(err)
		}
		if ws.OwnerID != fromID {
			return domain.ErrInvalidTransition
		}
		if err := tx.Model(&MembershipModel{}).Where("serviceDesk_id = ? AND user_id = ?", serviceDeskID, fromID).Update("role", string(domain.RoleAdmin)).Error; err != nil {
			return err
		}
		result := tx.Model(&MembershipModel{}).Where("serviceDesk_id = ? AND user_id = ? AND status = ?", serviceDeskID, toID, string(domain.MembershipActive)).Update("role", string(domain.RoleOwner))
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return domain.ErrInvalidTransition
		}
		return tx.Model(&ServiceDeskModel{}).Where("id = ?", serviceDeskID).Update("owner_id", toID).Error
	})
}

func invitationFromModel(m InvitationModel) domain.Invitation {
	return domain.Invitation{ID: m.ID, ServiceDeskID: m.ServiceDeskID, Email: m.Email, Role: domain.ServiceDeskRole(m.Role), InvitedBy: m.InvitedBy, Status: domain.InvitationStatus(m.Status), ExpiresAt: m.ExpiresAt, CreatedAt: m.CreatedAt}
}

func invitationModel(i domain.Invitation) InvitationModel {
	return InvitationModel{ID: i.ID, ServiceDeskID: i.ServiceDeskID, Email: i.Email, Role: string(i.Role), InvitedBy: i.InvitedBy, Status: string(i.Status), ExpiresAt: i.ExpiresAt, CreatedAt: i.CreatedAt}
}

func (r *Repository) CreateInvitation(ctx context.Context, i domain.Invitation) error {
	return mapError(r.db.WithContext(ctx).Create(&[]InvitationModel{invitationModel(i)}).Error)
}
func (r *Repository) InvitationByID(ctx context.Context, id string) (domain.Invitation, error) {
	var m InvitationModel
	err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error
	return invitationFromModel(m), mapError(err)
}
func (r *Repository) UpdateInvitation(ctx context.Context, i domain.Invitation) error {
	result := r.db.WithContext(ctx).Model(&InvitationModel{}).Where("id = ?", i.ID).Updates(invitationModel(i))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}
func (r *Repository) ListInvitations(ctx context.Context, serviceDeskID string) ([]domain.Invitation, error) {
	var models []InvitationModel
	if err := r.db.WithContext(ctx).Where("serviceDesk_id = ?", serviceDeskID).Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]domain.Invitation, len(models))
	for i, m := range models {
		items[i] = invitationFromModel(m)
	}
	return items, nil
}

func serviceApplicationFromModel(m ServiceApplicationModel) domain.ServiceApplication {
	return domain.ServiceApplication{ID: m.ID, ServiceDeskID: m.ServiceDeskID, Title: m.Title, Body: m.Body, Type: m.Type, Visibility: domain.ServiceApplicationVisibility(m.Visibility), Status: domain.ServiceApplicationStatus(m.Status), Priority: m.Priority, Tags: append([]string(nil), m.Tags...), CreatorID: m.CreatorID, AssigneeID: m.AssigneeID, CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt, DeletedAt: m.DeletedAt}
}
func serviceApplicationModel(c domain.ServiceApplication) ServiceApplicationModel {
	return ServiceApplicationModel{ID: c.ID, ServiceDeskID: c.ServiceDeskID, Title: c.Title, Body: c.Body, Type: c.Type, Visibility: string(c.Visibility), Status: string(c.Status), Priority: c.Priority, Tags: append([]string(nil), c.Tags...), CreatorID: c.CreatorID, AssigneeID: c.AssigneeID, CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt, DeletedAt: c.DeletedAt}
}
func (r *Repository) CreateServiceApplication(ctx context.Context, c domain.ServiceApplication) error {
	return mapError(r.db.WithContext(ctx).Create(&[]ServiceApplicationModel{serviceApplicationModel(c)}).Error)
}
func (r *Repository) UpdateServiceApplication(ctx context.Context, c domain.ServiceApplication) error {
	result := r.db.WithContext(ctx).Model(&ServiceApplicationModel{}).Where("id = ?", c.ID).Updates(serviceApplicationModel(c))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}
func (r *Repository) ServiceApplicationByID(ctx context.Context, id string) (domain.ServiceApplication, error) {
	var m ServiceApplicationModel
	err := r.db.WithContext(ctx).First(&m, "id = ? AND deleted_at IS NULL", id).Error
	return serviceApplicationFromModel(m), mapError(err)
}
func (r *Repository) ListServiceApplications(ctx context.Context, serviceDeskID string) ([]domain.ServiceApplication, error) {
	var models []ServiceApplicationModel
	if err := r.db.WithContext(ctx).Where("serviceDesk_id = ? AND deleted_at IS NULL", serviceDeskID).Order("updated_at DESC").Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]domain.ServiceApplication, len(models))
	for i, m := range models {
		items[i] = serviceApplicationFromModel(m)
	}
	return items, nil
}

func (r *Repository) CreateComment(ctx context.Context, c domain.Comment) error {
	m := CommentModel{ID: c.ID, ServiceApplicationID: c.ServiceApplicationID, AuthorID: c.AuthorID, Body: c.Body, Mentions: c.Mentions, CreatedAt: c.CreatedAt}
	return mapError(r.db.WithContext(ctx).Create(&[]CommentModel{m}).Error)
}
func (r *Repository) ListComments(ctx context.Context, serviceApplicationID string) ([]domain.Comment, error) {
	var models []CommentModel
	if err := r.db.WithContext(ctx).Where("serviceApplication_id = ?", serviceApplicationID).Order("created_at").Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]domain.Comment, len(models))
	for i, m := range models {
		items[i] = domain.Comment{ID: m.ID, ServiceApplicationID: m.ServiceApplicationID, AuthorID: m.AuthorID, Body: m.Body, Mentions: m.Mentions, CreatedAt: m.CreatedAt}
	}
	return items, nil
}
func (r *Repository) AppendActivity(ctx context.Context, a domain.Activity) error {
	m := ActivityModel{ID: a.ID, ServiceDeskID: a.ServiceDeskID, ActorID: a.ActorID, ServiceApplicationID: a.ServiceApplicationID, Kind: a.Kind, Metadata: a.Metadata, CreatedAt: a.CreatedAt}
	return mapError(r.db.WithContext(ctx).Create(&[]ActivityModel{m}).Error)
}
func (r *Repository) ListActivities(ctx context.Context, serviceDeskID string) ([]domain.Activity, error) {
	var models []ActivityModel
	if err := r.db.WithContext(ctx).Where("serviceDesk_id = ?", serviceDeskID).Order("created_at DESC").Limit(200).Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]domain.Activity, len(models))
	for i, m := range models {
		items[i] = domain.Activity{ID: m.ID, ServiceDeskID: m.ServiceDeskID, ActorID: m.ActorID, ServiceApplicationID: m.ServiceApplicationID, Kind: m.Kind, Metadata: m.Metadata, CreatedAt: m.CreatedAt}
	}
	return items, nil
}
func (r *Repository) AppendAudit(ctx context.Context, a domain.AuditEvent) error {
	m := AuditModel{ID: a.ID, ActorID: a.ActorID, ServiceDeskID: a.ServiceDeskID, Action: a.Action, TargetType: a.TargetType, TargetID: a.TargetID, RequestID: a.RequestID, CreatedAt: a.CreatedAt}
	return mapError(r.db.WithContext(ctx).Create(&[]AuditModel{m}).Error)
}
func (r *Repository) ListAudits(ctx context.Context) ([]domain.AuditEvent, error) {
	var models []AuditModel
	if err := r.db.WithContext(ctx).Order("created_at DESC").Limit(1000).Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]domain.AuditEvent, len(models))
	for i, m := range models {
		items[i] = domain.AuditEvent{ID: m.ID, ActorID: m.ActorID, ServiceDeskID: m.ServiceDeskID, Action: m.Action, TargetType: m.TargetType, TargetID: m.TargetID, RequestID: m.RequestID, CreatedAt: m.CreatedAt}
	}
	return items, nil
}

func tokenFromModel(m RefreshTokenModel) domain.RefreshToken {
	return domain.RefreshToken{Hash: m.Hash, UserID: m.UserID, FamilyID: m.FamilyID, ExpiresAt: m.ExpiresAt, UsedAt: m.UsedAt, RevokedAt: m.RevokedAt}
}
func tokenModel(t domain.RefreshToken) RefreshTokenModel {
	return RefreshTokenModel{Hash: t.Hash, UserID: t.UserID, FamilyID: t.FamilyID, ExpiresAt: t.ExpiresAt, UsedAt: t.UsedAt, RevokedAt: t.RevokedAt}
}
func (r *Repository) StoreRefreshToken(ctx context.Context, t domain.RefreshToken) error {
	return mapError(r.db.WithContext(ctx).Create(&[]RefreshTokenModel{tokenModel(t)}).Error)
}
func (r *Repository) RefreshToken(ctx context.Context, hash string) (domain.RefreshToken, error) {
	var m RefreshTokenModel
	err := r.db.WithContext(ctx).First(&m, "hash = ?", hash).Error
	return tokenFromModel(m), mapError(err)
}
func (r *Repository) UpdateRefreshToken(ctx context.Context, t domain.RefreshToken) error {
	return r.db.WithContext(ctx).Save(&RefreshTokenModel{Hash: t.Hash, UserID: t.UserID, FamilyID: t.FamilyID, ExpiresAt: t.ExpiresAt, UsedAt: t.UsedAt, RevokedAt: t.RevokedAt}).Error
}

func (r *Repository) ConsumeRefreshToken(ctx context.Context, hash string, now time.Time) (domain.RefreshToken, error) {
	var result domain.RefreshToken
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var m RefreshTokenModel
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&m, "hash = ?", hash).Error; err != nil {
			return mapError(err)
		}
		token := tokenFromModel(m)
		if err := token.CanRotate(now); err != nil {
			return err
		}
		updates := tx.Model(&RefreshTokenModel{}).Where("hash = ? AND used_at IS NULL AND revoked_at IS NULL", hash).Update("used_at", now)
		if updates.Error != nil {
			return updates.Error
		}
		if updates.RowsAffected == 0 {
			return domain.ErrTokenReplayed
		}
		token.UsedAt = &now
		result = token
		return nil
	})
	return result, err
}

func (r *Repository) RevokeTokenFamily(ctx context.Context, familyID string, now time.Time) error {
	return r.db.WithContext(ctx).Model(&RefreshTokenModel{}).Where("family_id = ? AND revoked_at IS NULL", familyID).Update("revoked_at", now).Error
}

func (r *Repository) DoIdempotent(ctx context.Context, scope string, fn func() (string, error)) (string, error) {
	entry := IdempotencyModel{Scope: scope, State: "running", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
	result := r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&entry)
	if result.Error != nil {
		return "", result.Error
	}
	if result.RowsAffected == 0 {
		var existing IdempotencyModel
		for i := 0; i < 100; i++ {
			if err := r.db.WithContext(ctx).First(&existing, "scope = ?", scope).Error; err != nil {
				return "", err
			}
			if existing.State == "done" {
				return existing.Value, nil
			}
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-time.After(10 * time.Millisecond):
			}
		}
		return "", errors.New("idempotency operation timed out")
	}
	value, err := fn()
	if err != nil {
		_ = r.db.WithContext(ctx).Delete(&IdempotencyModel{}, "scope = ?", scope).Error
		return "", err
	}
	if err := r.db.WithContext(ctx).Model(&IdempotencyModel{}).Where("scope = ?", scope).Updates(map[string]any{"state": "done", "value": value, "updated_at": time.Now().UTC()}).Error; err != nil {
		return "", err
	}
	return value, nil
}

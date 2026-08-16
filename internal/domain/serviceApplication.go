package domain

import "time"

type ServiceApplicationVisibility string

const (
	VisibilityPublic    ServiceApplicationVisibility = "public"
	VisibilityServiceDesk ServiceApplicationVisibility = "serviceDesk"
	VisibilityPrivate   ServiceApplicationVisibility = "private"
)

type ServiceApplicationStatus string

const (
	ServiceApplicationDraft     ServiceApplicationStatus = "draft"
	ServiceApplicationPublished ServiceApplicationStatus = "published"
	ServiceApplicationArchived  ServiceApplicationStatus = "archived"
)

type ServiceApplication struct {
	ID          string         `json:"id"`
	ServiceDeskID string         `json:"serviceDesk_id"`
	Title       string         `json:"title"`
	Body        string         `json:"body"`
	Type        string         `json:"type"`
	Visibility  ServiceApplicationVisibility `json:"visibility"`
	Status      ServiceApplicationStatus     `json:"status"`
	Priority    int            `json:"priority"`
	Tags        []string       `json:"tags"`
	Attachments []Attachment   `json:"attachments"`
	CreatorID   string         `json:"creator_id"`
	AssigneeID  string         `json:"assignee_id,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   *time.Time     `json:"deleted_at,omitempty"`
}

type Attachment struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	ContentType string `json:"content_type"`
	Size        int64  `json:"size"`
}

type Comment struct {
	ID        string    `json:"id"`
	ServiceApplicationID    string    `json:"serviceApplication_id"`
	AuthorID  string    `json:"author_id"`
	Body      string    `json:"body"`
	Mentions  []string  `json:"mentions"`
	CreatedAt time.Time `json:"created_at"`
}

func (c ServiceApplication) CanTransition(to ServiceApplicationStatus) bool {
	switch c.Status {
	case ServiceApplicationDraft:
		return to == ServiceApplicationPublished || to == ServiceApplicationArchived
	case ServiceApplicationPublished:
		return to == ServiceApplicationArchived || to == ServiceApplicationDraft
	case ServiceApplicationArchived:
		return to == ServiceApplicationDraft
	default:
		return false
	}
}

func CanViewServiceApplication(actor User, serviceApplication ServiceApplication, member *Membership) bool {
	if actor.Status != UserActive || serviceApplication.DeletedAt != nil {
		return false
	}
	if actor.Role == PlatformAdmin {
		return true
	}
	if serviceApplication.CreatorID == actor.ID || serviceApplication.AssigneeID == actor.ID {
		return true
	}
	switch serviceApplication.Visibility {
	case VisibilityPublic:
		return serviceApplication.Status == ServiceApplicationPublished
	case VisibilityServiceDesk:
		return member != nil && member.Status == MembershipActive
	case VisibilityPrivate:
		return member != nil && member.Status == MembershipActive
	default:
		return false
	}
}

func CanEditServiceApplication(actor User, serviceApplication ServiceApplication, member *Membership) bool {
	if actor.Role == PlatformAdmin || actor.ID == serviceApplication.CreatorID {
		return true
	}
	return member != nil && member.Status == MembershipActive && (member.Role == RoleOwner || member.Role == RoleAdmin)
}

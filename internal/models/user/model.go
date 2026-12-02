package user

import (
	"slices"

	"visitor-guard/internal/enums"
	audit "visitor-guard/internal/models/audit"
)

type User struct {
	ID          int64    `json:"id"`
	Username    string   `json:"username"`
	Email       string   `json:"email"`
	Name        string   `json:"name"`
	RoleID      int64    `json:"role_id"`
	Role        string   `json:"role"`
	Active      bool     `json:"active"`
	CreatedAt   string   `json:"created_at"`
	Permissions []string `json:"permissions,omitempty"`
}

func (u User) Can(permission string) bool {
	return slices.Contains(u.Permissions, permission)
}

func (u User) CanGrant(permissions []string) bool {
	return !slices.ContainsFunc(permissions, func(p string) bool { return !u.Can(p) })
}

type Account struct {
	User
	PasswordHash string
}

type Actor struct {
	User
	IP string
}

func System() Actor {
	return Actor{User: User{RoleID: enums.SuperAdminRoleID, Permissions: enums.AllPermissions()}, IP: "local"}
}

func (a Actor) Entry(action, entity string, entityID int64) audit.Entry {
	entry := audit.Entry{Action: action, Entity: entity, IP: a.IP}
	if a.ID != 0 {
		entry.ActorID = &a.ID
	}
	if entityID != 0 {
		entry.EntityID = &entityID
	}
	return entry
}

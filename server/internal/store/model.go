package store

import "time"

type PlatformAccount struct {
	ID                 string
	Username           string
	PasswordHash       string
	MustChangePassword bool
	Status             string
	CreatedAt          time.Time
}

type Session struct {
	IDHash          string
	SubjectType     string
	SubjectID       string
	CreatedAt       time.Time
	LastSeenAt      time.Time
	ExpiresAt       time.Time
	CurrentTenantID string
	CSRF            string
	Revoked         bool
}

type Tenant struct {
	ID        string
	Name      string
	Status    string
	CreatedAt time.Time
}

type Grant struct {
	ID                string
	TenantID          string
	PlatformAccountID string
}

type OrgUnit struct {
	ID       string
	TenantID string
	ParentID string
	Name     string
}

type Role struct {
	ID       string
	TenantID string
	Name     string
}

type Audit struct {
	ID         string
	At         time.Time
	AtMust     string
	ActorType  string
	ActorID    string
	ActorLabel string
	TenantID   string
	Action     string
	ObjectType string
	ObjectID   string
	Summary    string
}

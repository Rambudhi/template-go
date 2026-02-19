package entities

import (
	"database/sql"
	"time"

	"templateweb/internal/pkg/utils"

	"github.com/google/uuid"
)

const (
	UserStatusActive    = "active"
	UserStatusInactive  = "inactive"
	UserStatusSuspended = "suspended"
)

type User struct {
	ID          uuid.UUID      `db:"id"`
	Email       string         `db:"email"`
	Password    string         `db:"password"`
	Role        string         `db:"role"`
	CreatedTime time.Time      `db:"created_time"`
	UpdatedTime sql.NullTime   `db:"updated_time"`
	LastLogin   sql.NullTime   `db:"last_login"`
	Name        string         `db:"name"`
	Status      string         `db:"status"`
	PhoneNumber sql.NullString `db:"phone_number"`
}

type FilterUser struct {
	ID      string
	Name    string
	Email   string
	Roles   []string
	Keyword string
	Status  string
	utils.PaginationStruct
}

type UpdateUser struct {
	Name  string
	Email string
}

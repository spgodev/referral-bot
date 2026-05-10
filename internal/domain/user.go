package domain

import "time"

type UserRole string

const (
	UserRoleUser  UserRole = "user"
	UserRoleAdmin UserRole = "admin"
)

type User struct {
	ID         int64
	TelegramID int64
	Username   *string
	Name       *string
	Role       UserRole
	CreatedAt  time.Time
}

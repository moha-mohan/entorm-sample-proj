package dto

import "github.com/google/uuid"

type UserDto struct {
	ID       uuid.UUID
	Username string
	Age      int
}

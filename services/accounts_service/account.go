package accounts_service

import (
	"context"

	"github.com/google/uuid"
)

type ID = uuid.UUID

func NewID() ID {
	return ID(uuid.New())
}

func ParseID(id string) (ID, error) {
	return uuid.Parse(id)
}

type Account struct {
	ID        ID
	Name      string
	Username  string
	Email     string
	CreatedAt string
	UpdatedAt string
	DeletedAt string
}

type AccountRepository interface {
	CreateAccount(ctx context.Context, name, email string) (Account, error)
	UpdateAccount(ctx context.Context, accountID ID, account Account) (Account, error)
	DeleteAccount(ctx context.Context, id string, permanent bool) error
}

package service

import (
	storages "github.com/totorialman/go-test-task-2026/gw-currency-wallet/internal/storage"
	"github.com/satori/uuid"
)

func (u User) toStorage() storages.User {
	return storages.User{
		ID:           u.ID,
		Login:        u.Login,
		Email:        u.Email,
		PasswordHash: u.PasswordHash,
	}
}

func (w Wallet) toStorage() storages.Wallet {
	return storages.Wallet{
		ID:         w.ID,
		UserID:     w.UserID,
		USDBalance: w.USDBalance,
		RUBBalance: w.RUBBalance,
		EURBalance: w.EURBalance,
	}
}

func fromStorageUser(u storages.User) User {
	return User{
		ID:           u.ID,
		Login:        u.Login,
		Email:        u.Email,
		PasswordHash: u.PasswordHash,
	}
}

func fromStorageWallet(w storages.Wallet) Wallet {
	return Wallet{
		ID:         w.ID,
		UserID:     w.UserID,
		USDBalance: w.USDBalance,
		RUBBalance: w.RUBBalance,
		EURBalance: w.EURBalance,
	}
}

func newUserWithPassword(login, email, password string, salt []byte) User {
	return User{
		ID:           uuid.NewV4(),
		Login:        login,
		Email:        email,
		PasswordHash: HashPassword(salt, password),
	}
}
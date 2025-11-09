package repository

import (
	"context"
	"fido2/model"
	"log/slog"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type SQLite struct {
	client *gorm.DB
}

func (s *SQLite) Connect(path string) {
	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{})
	if err != nil {
		panic("failed to connect database: " + err.Error())
	}
	s.client = db

	if err := s.client.AutoMigrate(model.User{}); err != nil {
		slog.Warn("failed auto migrate user", "err", err)
	}

	if err := s.client.AutoMigrate(model.PasskeyCredential{}); err != nil {
		slog.Warn("failed auto migrate passkey_credential", "err", err)
	}
}

func (s *SQLite) GetUserByUsername(ctx context.Context, username string) (model.User, error) {
	return gorm.G[model.User](s.client).Where("username = ?", username).First(ctx)
}

func (s *SQLite) CreateUser(ctx context.Context, user *model.User) error {
	return gorm.G[model.User](s.client).Create(ctx, user)
}

func (s *SQLite) AddPasskeyCredential(ctx context.Context, userId int64, cred *model.PasskeyCredential) error {
	return gorm.G[model.PasskeyCredential](s.client).Create(ctx, cred)
}

func (s *SQLite) GetPasskeyCredentials(ctx context.Context, userId int64) ([]model.PasskeyCredential, error) {
	return gorm.G[model.PasskeyCredential](s.client).Where("user_id = ?", userId).Find(ctx)
}

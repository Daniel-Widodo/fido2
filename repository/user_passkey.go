package repository

import (
	"context"
	"fido2/model"
	"fmt"
	"log/slog"

	"github.com/go-webauthn/webauthn/webauthn"
)

type UserPasskey struct {
	Id                  int64
	Username            string
	Email               string
	Name                string
	webauthnCredentials []webauthn.Credential
	db                  *SQLite
}

func NewUserPasskey(user model.User, db *SQLite) *UserPasskey {
	return &UserPasskey{
		Id:       user.Id,
		Username: user.Username,
		Email:    user.Email,
		Name:     user.Name,
		db:       db,
	}
}

func (u *UserPasskey) WebAuthnID() []byte          { return []byte(fmt.Sprintf("%d", u.Id)) }
func (u *UserPasskey) WebAuthnName() string        { return u.Username }
func (u *UserPasskey) WebAuthnDisplayName() string { return u.Name }

func (u *UserPasskey) WebAuthnCredentials() []webauthn.Credential {

	credentials, err := u.db.GetPasskeyCredentials(context.Background(), u.Id)
	if err != nil {
		slog.Warn("fail get passkey credentials", "user_id", u.Id, "err", err)
		return u.webauthnCredentials
	}

	for _, cred := range credentials {
		u.webauthnCredentials = append(u.webauthnCredentials, cred.GetWebauthnCredentials())
	}

	return u.webauthnCredentials
}

func (u *UserPasskey) AddCredential(cred *webauthn.Credential) error {

	passkeyCredential := model.NewPasskeyCredentials(u.Id, cred)

	return u.db.AddPasskeyCredential(context.Background(), u.Id, &passkeyCredential)
}

func (u *UserPasskey) GetUserModel() model.User {
	return model.User{
		Id:       u.Id,
		Username: u.Username,
		Email:    u.Email,
		Name:     u.Name,
	}
}

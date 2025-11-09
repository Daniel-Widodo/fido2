package main

import (
	"fido2/apphttp"
	"fido2/repository"

	"github.com/go-webauthn/webauthn/webauthn"
)

type User struct {
	ID          []byte
	Name        string
	DisplayName string
	Credentials []webauthn.Credential
}

// implementasi interface webauthn.User
func (u *User) WebAuthnID() []byte                         { return u.ID }
func (u *User) WebAuthnName() string                       { return u.Name }
func (u *User) WebAuthnDisplayName() string                { return u.DisplayName }
func (u *User) WebAuthnCredentials() []webauthn.Credential { return u.Credentials }
func (u *User) AddCredential(cred webauthn.Credential)     { u.Credentials = append(u.Credentials, cred) }

func main() {
	RelayingPartyOrigins := []string{
		"http://localhost:8080",
	}

	wa, err := webauthn.New(&webauthn.Config{
		RPDisplayName: "Demo FIDO2 App",
		RPID:          "localhost",
		RPOrigins:     RelayingPartyOrigins,
	})
	if err != nil {
		panic("failed create webauthn: " + err.Error())
	}

	redis := repository.RedisCache{}
	redis.Connect("localhost:6379", "", 0)

	sqlite := repository.SQLite{}
	sqlite.Connect("db.sqlite")

	// sqlite.CreateUser(context.Background(), &model.User{
	// 	Id:       12092,
	// 	Username: "daniel",
	// 	Email:    "daniel@mail.com",
	// 	Name:     "daniel christianto widodo",
	// })

	// sqlite.AddPasskeyCredential(context.Background(), 12092, &model.PasskeyCredential{
	// 	UserId: 9081039892,
	// })

	handler := apphttp.Handler{
		Cache: redis,
		Db:    sqlite,
		Wa:    wa,
	}

	apphttp.StartHttpServer(8080, handler)
}

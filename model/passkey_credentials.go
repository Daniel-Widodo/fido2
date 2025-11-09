package model

import (
	"encoding/json"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
)

type PasskeyCredential struct {
	Id        []byte `gorm:"primaryKey"`
	UserId    int64
	PublicKey []byte
	SignCount int64
	Aaguid    []byte
	Transport []byte // []string
	Flags     []byte
	CreatedAt int64
}

func (p *PasskeyCredential) GetWebauthnCredentials() webauthn.Credential {

	transport := []protocol.AuthenticatorTransport{}
	json.Unmarshal(p.Transport, &transport)

	flags := webauthn.CredentialFlags{}
	json.Unmarshal(p.Flags, &flags)

	return webauthn.Credential{
		ID:        p.Id,
		PublicKey: p.PublicKey,
		Transport: transport,
		Authenticator: webauthn.Authenticator{
			AAGUID:    p.Aaguid,
			SignCount: uint32(p.SignCount),
		},
		Flags: flags,
	}
}

func NewPasskeyCredentials(userId int64, cred *webauthn.Credential) PasskeyCredential {

	transportBytes, _ := json.Marshal(cred.Transport)
	flagsBytes, _ := json.Marshal(cred.Flags)

	return PasskeyCredential{
		Id:        cred.ID,
		UserId:    userId,
		PublicKey: cred.PublicKey,
		Aaguid:    cred.Authenticator.AAGUID,
		SignCount: int64(cred.Authenticator.SignCount),
		Transport: transportBytes,
		Flags:     flagsBytes,
		CreatedAt: time.Now().Unix(),
	}
}

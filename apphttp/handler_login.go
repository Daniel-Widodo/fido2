package apphttp

import (
	"context"
	"encoding/json"
	"fido2/repository"
	"net/http"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
)

const CACHE_KEY_SESSION_VALIDATE = "passkey_session_validate_"

type Handler struct {
	Cache repository.RedisCache
	Db    repository.SQLite
	Wa    *webauthn.WebAuthn
}

// --- LOGIN ---
func (h *Handler) BeginLogin(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "application/json")
	username := r.URL.Query().Get("username")
	ctx, cancel := context.WithTimeout(r.Context(), time.Second*3)
	defer cancel()

	user, err := h.Db.GetUserByUsername(ctx, username)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error": err.Error(),
		})
	}

	options, session, err := h.Wa.BeginLogin(repository.NewUserPasskey(user, &h.Db))
	if err != nil {
		http.Error(w, "fail create challange options"+err.Error(), 400)
		return
	}

	sessionByte, err := json.Marshal(session)
	if err != nil {
		json.NewEncoder(w).Encode("failed marshal session challange: " + err.Error())
	}

	if err := h.Cache.Client.Set(ctx, CACHE_KEY_SESSION_VALIDATE+username, sessionByte, time.Hour).Err(); err != nil {
		http.Error(w, "fail save challange session: "+err.Error(), 500)
		return
	}

	json.NewEncoder(w).Encode(options)
}

func (h *Handler) finishLogin(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "application/json")
	username := r.URL.Query().Get("username")
	ctx, cancel := context.WithTimeout(r.Context(), time.Second*3)
	defer cancel()

	user, err := h.Db.GetUserByUsername(ctx, username)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error": err.Error(),
		})
	}

	var session webauthn.SessionData
	cacheByte, err := h.Cache.Client.Get(ctx, CACHE_KEY_SESSION_VALIDATE+username).Bytes()
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte("fail get session cache: " + err.Error()))
		return
	}

	err = json.Unmarshal(cacheByte, &session)
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte("fail unmarshal session cache: " + err.Error()))
		return
	}

	_, err = h.Wa.FinishLogin(repository.NewUserPasskey(user, &h.Db), session, r)
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte("fail finishing login, check challange : " + err.Error()))
		return
	}
	w.Header().Add("Content-Type", "application/json")
	w.Write([]byte("Login success!"))
}

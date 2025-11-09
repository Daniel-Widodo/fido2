package apphttp

import (
	"context"
	"encoding/json"
	"fido2/repository"
	"net/http"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
)

const CACHE_KEY_SESSION_REGISTER = "passkey_session_register_"

// --- REGISTER ---
func (h *Handler) beginRegistration(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "application/json")
	username := r.URL.Query().Get("username")
	ctx, cancel := context.WithTimeout(r.Context(), time.Second*3)
	defer cancel()

	user, err := h.Db.GetUserByUsername(ctx, username)
	if err != nil {
		http.Error(w, "fail get user: "+err.Error(), 500)
		return
	}

	options, session, err := h.Wa.BeginRegistration(repository.NewUserPasskey(user, &h.Db))
	if err != nil {
		http.Error(w, "fail create session options: "+err.Error(), 500)
		return
	}

	b, err := json.Marshal(session)
	if err != nil {
		json.NewEncoder(w).Encode("failed marshal session challange: " + err.Error())
	}

	if err := h.Cache.Client.Set(ctx, CACHE_KEY_SESSION_REGISTER+username, b, time.Hour).Err(); err != nil {
		http.Error(w, "fail save challange session: "+err.Error(), 500)
		return
	}

	json.NewEncoder(w).Encode(options)
}

func (h *Handler) finishRegistration(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "application/json")
	username := r.URL.Query().Get("username")
	ctx, cancel := context.WithTimeout(r.Context(), time.Second*3)
	defer cancel()

	var session webauthn.SessionData
	cacheByte, err := h.Cache.Client.Get(ctx, CACHE_KEY_SESSION_REGISTER+username).Bytes()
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

	user, err := h.Db.GetUserByUsername(ctx, username)
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte("fail get users: " + err.Error()))
		return
	}

	userPasskey := repository.NewUserPasskey(user, &h.Db)

	credential, err := h.Wa.FinishRegistration(userPasskey, session, r)
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte("fail creating credential: " + err.Error()))

		return
	}

	err = userPasskey.AddCredential(credential)
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte("fail save passkey credential: " + err.Error()))
		return
	}

	w.Write([]byte("Registration success!"))
}

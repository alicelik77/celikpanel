package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/alicelik/celikpanel/internal/languages"
)

// The language a person reads the panel in (migration 090), kept for the
// letters the panel writes to them (letterLanguage). Every signed-in person
// reads and writes only their own: the account comes from the session, never
// from the request. Sign-in, rights and sessions do not read it.
//
// Kişinin paneli okuduğu dil; ona yazılan mektuplar içindir. Herkes yalnız
// kendi dilini okur ve yazar; hesap oturumdan gelir.

const (
	accountLanguagePath         = "/api/v1/me/language"
	accountLanguageMaxBodyBytes = 256
)

type accountLanguageView struct {
	Language string `json:"language"`
}

func (p *Panel) handleAccountLanguage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	caller := currentCaller(r)
	if caller == nil || caller.ID <= 0 {
		writeCodedError(w, http.StatusUnauthorized, errCodeAuthRequired, "authentication required", "")
		return
	}
	switch r.Method {
	case http.MethodGet:
		var view accountLanguageView
		if err := p.db.GetDB().QueryRowContext(r.Context(), `SELECT language FROM users WHERE id = ?`, caller.ID).Scan(&view.Language); err != nil {
			writeServerErrorFor(w, r, err)
			return
		}
		_ = json.NewEncoder(w).Encode(view)
	case http.MethodPut:
		// Someone signed in as this person ("Log in as") reads the panel in
		// their own language, not in this person's.
		if caller.ImpersonatorID > 0 {
			writeClientError(w, http.StatusConflict, "the language is kept for the person themselves; nothing was changed")
			return
		}
		var body accountLanguageView
		decoder := json.NewDecoder(io.LimitReader(r.Body, accountLanguageMaxBodyBytes))
		decoder.DisallowUnknownFields()
		var trailing any
		if err := decoder.Decode(&body); err != nil || !errors.Is(decoder.Decode(&trailing), io.EOF) || body.Language == "" || languages.Offered(body.Language) != body.Language {
			writeClientError(w, http.StatusBadRequest, "language must be one the panel offers; nothing was changed")
			return
		}
		if _, err := p.db.GetDB().ExecContext(r.Context(), `UPDATE users SET language = ? WHERE id = ?`, body.Language, caller.ID); err != nil {
			writeServerErrorFor(w, r, err)
			return
		}
		_ = json.NewEncoder(w).Encode(body)
	default:
		w.Header().Set("Allow", "GET, PUT")
		writeClientError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

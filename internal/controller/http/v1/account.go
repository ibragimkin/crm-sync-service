package v1

import (
	_ "context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"net/url"

	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/domain"

	"github.com/go-chi/chi/v5"
)

func (h *V1) CreateAccount(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var acc domain.Account
	if err := json.NewDecoder(r.Body).Decode(&acc); err != nil {
		errorAndLog(w, fmt.Errorf("invalid body: %w", err), http.StatusBadRequest)
		return
	}

	if err := h.accountService.CreateAccount(ctx, &acc); err != nil {
		errorAndLog(w, err, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(acc); err != nil {
		errorAndLog(w, fmt.Errorf("encode error: %w", err), http.StatusInternalServerError)
		return
	}
}

func (h *V1) GetAllAccounts(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	accounts, err := h.accountService.GetAllAccounts(ctx)
	if err != nil {
		errorAndLog(w, err, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(accounts); err != nil {
		errorAndLog(w, fmt.Errorf("encode error: %w", err), http.StatusInternalServerError)
		return
	}
}

func (h *V1) GetAccountByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := chi.URLParam(r, "id")
	if id == "" {
		errorAndLog(w, fmt.Errorf("missing id"), http.StatusBadRequest)
		return
	}

	acc, err := h.accountService.GetAccount(ctx, id)
	if err != nil {
		errorAndLog(w, err, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(acc); err != nil {
		errorAndLog(w, fmt.Errorf("encode error: %w", err), http.StatusInternalServerError)
		return
	}
}

func (h *V1) UpdateAccount(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := chi.URLParam(r, "id")
	if id == "" {
		errorAndLog(w, fmt.Errorf("missing id"), http.StatusBadRequest)
		return
	}

	var acc domain.Account
	if err := json.NewDecoder(r.Body).Decode(&acc); err != nil {
		errorAndLog(w, fmt.Errorf("invalid body: %w", err), http.StatusBadRequest)
		return
	}

	if acc.ID == "" {
		acc.ID = id
	}

	if err := h.accountService.UpdateAccount(ctx, &acc); err != nil {
		errorAndLog(w, err, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(acc); err != nil {
		errorAndLog(w, fmt.Errorf("encode error: %w", err), http.StatusInternalServerError)
		return
	}
}

func (h *V1) DeleteAccount(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := chi.URLParam(r, "id")
	if id == "" {
		errorAndLog(w, fmt.Errorf("missing id"), http.StatusBadRequest)
		return
	}

	if err := h.accountService.DeleteAccount(ctx, &domain.Account{ID: id}); err != nil {
		errorAndLog(w, err, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *V1) AddUnisenderKey(w http.ResponseWriter, r *http.Request) {
	log.Printf("Got add unisender key request")
	ctx := r.Context()
	addUnisenderKeyDTO := AddUnisenderKeyDTO{}
	bodyBytes, err := ioutil.ReadAll(r.Body)
	if err != nil {
		log.Printf("failed to read request body: %w", err)
	}

	// Парсинг данных в формате x-www-form-urlencoded
	params, err := url.ParseQuery(string(bodyBytes))
	if err != nil {
		log.Printf("failed to parse form data: %w", err)
	}

	addUnisenderKeyDTO.UnisenderKey = params.Get("unisender_key")
	addUnisenderKeyDTO.AccountID = params.Get("account_id")

	err = h.accountService.AddUnisenderKey(ctx, addUnisenderKeyDTO.AccountID, addUnisenderKeyDTO.UnisenderKey)
	if err != nil {
		log.Printf(err.Error())
		errorAndLog(w, err, http.StatusInternalServerError)
		return
	}
	log.Printf("Added unisender key")
	w.WriteHeader(http.StatusOK)
}

type AddUnisenderKeyDTO struct {
	UnisenderKey string `json:"unisender_key"`
	AccountID    string `json:"account_id"`
}

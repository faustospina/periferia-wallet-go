package httpapi

import (
	"net/http"
	"strings"

	"periferia/internal/application"
	"periferia/internal/domain"
)

type Handler struct {
	createAccount application.CreateAccount
	getAccount    application.GetAccount
	transferFunds application.TransferFunds
	mux           *http.ServeMux
}

func NewHandler(
	createAccount application.CreateAccount,
	getAccount application.GetAccount,
	transferFunds application.TransferFunds,
) http.Handler {
	h := &Handler{
		createAccount: createAccount,
		getAccount:    getAccount,
		transferFunds: transferFunds,
		mux:           http.NewServeMux(),
	}
	h.mux.HandleFunc("POST /accounts", h.createAccountHandler)
	h.mux.HandleFunc("GET /accounts/{id}", h.getAccountHandler)
	h.mux.HandleFunc("POST /transfers", h.transferHandler)
	h.mux.HandleFunc("/", h.notFoundHandler)
	return h
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if allowedMethod := allowedMethod(r.URL.Path); allowedMethod != "" && r.Method != allowedMethod {
		writeMethodNotAllowed(w, allowedMethod)
		return
	}
	h.mux.ServeHTTP(w, r)
}

func (h *Handler) createAccountHandler(w http.ResponseWriter, r *http.Request) {
	var req accountRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	out, err := h.createAccount.Execute(r.Context(), toCreateAccountInput(req))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toAccountResponse(out.Account))
}

func (h *Handler) getAccountHandler(w http.ResponseWriter, r *http.Request) {
	out, err := h.getAccount.Execute(r.Context(), application.GetAccountInput{
		ID: domain.AccountID(r.PathValue("id")),
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toAccountResponse(out.Account))
}

func (h *Handler) transferHandler(w http.ResponseWriter, r *http.Request) {
	var req transferRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	out, err := h.transferFunds.Execute(r.Context(), toTransferFundsInput(req))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toTransferResponse(out.Transfer))
}

func (h *Handler) notFoundHandler(w http.ResponseWriter, _ *http.Request) {
	writeError(w, http.StatusNotFound, "not found")
}

func allowedMethod(path string) string {
	switch path {
	case "/accounts", "/transfers":
		return http.MethodPost
	}

	accountID := strings.TrimPrefix(path, "/accounts/")
	if accountID != path && accountID != "" && !strings.Contains(accountID, "/") {
		return http.MethodGet
	}
	return ""
}

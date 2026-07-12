// backend/handlers/user_handler.go

package handlers

import (
	"encoding/json"
	"net/http"

	"example.com/app/internal/domain"
	"example.com/app/internal/service"
)

type UserHandler struct {
	svc *service.UserService
}

func NewUserHandler(svc *service.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

func (h *UserHandler) List(w http.ResponseWriter, r *http.Request) {
	region := r.URL.Query().Get("region")
	users, err := h.svc.List(r.Context(), region)
	if err != nil {
		api.RespondError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

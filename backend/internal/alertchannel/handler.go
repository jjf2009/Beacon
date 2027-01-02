package alertchannel

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/jjf2009/beacon/backend/internal/utils/response"
)

type CreateRequest struct {
	Type       string `json:"type" validate:"required,oneof=discord slack"`
	WebhookURL string `json:"webhook_url" validate:"required,url"`
}

// Create adds a Discord or Slack alert webhook to a project.
// POST /api/projects/{id}/alert-channels
func Create(svc *Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		projectID := r.PathValue("id")
		if projectID == "" {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("missing project ID")))
			return
		}

		var req CreateRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}

		if err := validator.New().Struct(req); err != nil {
			validateErrs := err.(validator.ValidationErrors)
			response.WriteJson(w, http.StatusBadRequest, response.ValidationError(validateErrs))
			return
		}

		ch, err := svc.Create(projectID, req.Type, req.WebhookURL)
		if err != nil {
			slog.Error("failed to create alert channel", "project_id", projectID, "error", err)
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}

		response.WriteJson(w, http.StatusCreated, ch)
	}
}

// ListByProject returns all alert channels for a project.
// GET /api/projects/{id}/alert-channels
func ListByProject(svc *Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		projectID := r.PathValue("id")
		if projectID == "" {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("missing project ID")))
			return
		}

		channels, err := svc.ListByProject(projectID)
		if err != nil {
			slog.Error("failed to list alert channels", "project_id", projectID, "error", err)
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}

		response.WriteJson(w, http.StatusOK, channels)
	}
}

// Delete removes an alert channel by ID.
// DELETE /api/alert-channels/{id}
func Delete(svc *Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if id == "" {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("missing alert channel ID")))
			return
		}

		ch, err := svc.Delete(id)
		if err != nil {
			if strings.Contains(err.Error(), "not found") {
				response.WriteJson(w, http.StatusNotFound, response.GeneralError(err))
				return
			}
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}

		response.WriteJson(w, http.StatusOK, ch)
	}
}

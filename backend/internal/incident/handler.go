package incident

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/jjf2009/beacon/backend/internal/utils/response"
)

// ListOpen returns all currently active (non-resolved) incidents.
// GET /api/incidents
func ListOpen(svc *Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		incidents, err := svc.ListOpen()
		if err != nil {
			slog.Error("failed to list open incidents", "error", err)
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}

		response.WriteJson(w, http.StatusOK, incidents)
	}
}

// GetById returns a single incident by its ID.
// GET /api/incidents/{id}
func GetById(svc *Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if id == "" {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("missing incident ID")))
			return
		}

		incident, err := svc.GetDetailById(id)
		if err != nil {
			slog.Error("failed to get incident", "incident_id", id, "error", err)
			if strings.Contains(err.Error(), "not found") {
				response.WriteJson(w, http.StatusNotFound, response.GeneralError(err))
				return
			}
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}

		response.WriteJson(w, http.StatusOK, incident)
	}
}

// UpdateStatus updates the status of an incident (e.g. open → investigating).
// PUT /api/incidents/{id}/status
func UpdateStatus(svc *Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if id == "" {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("missing incident ID")))
			return
		}

		var req struct {
			Status string `json:"status"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("invalid request body")))
			return
		}
		if req.Status == "" {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("status is required")))
			return
		}

		updated, err := svc.UpdateStatus(id, req.Status)
		if err != nil {
			slog.Error("failed to update incident status", "incident_id", id, "status", req.Status, "error", err)
			if strings.Contains(err.Error(), "not found") {
				response.WriteJson(w, http.StatusNotFound, response.GeneralError(err))
				return
			}
			if strings.Contains(err.Error(), "invalid status") {
				response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
				return
			}
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}

		response.WriteJson(w, http.StatusOK, updated)
	}
}

// ListByEndpoint returns all incidents (past and present) for a given endpoint.
// GET /api/endpoints/{id}/incidents
func ListByEndpoint(svc *Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		endpointID := r.PathValue("id")
		if endpointID == "" {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("missing endpoint ID")))
			return
		}

		incidents, err := svc.ListByEndpoint(endpointID)
		if err != nil {
			slog.Error("failed to list incidents for endpoint", "endpoint_id", endpointID, "error", err)
			if strings.Contains(err.Error(), "not found") {
				response.WriteJson(w, http.StatusNotFound, response.GeneralError(err))
				return
			}
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}

		response.WriteJson(w, http.StatusOK, incidents)
	}
}

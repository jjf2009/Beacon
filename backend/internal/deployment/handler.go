package deployment

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/jjf2009/beacon/backend/internal/utils/response"
)

type CreateRequest struct {
	Version     string `json:"version" validate:"required"`
	Commit      string `json:"commit"`
	Environment string `json:"environment"`
	DeployedBy  string `json:"deployed_by"`
}

// Create records a new deployment for a project.
// POST /api/projects/{id}/deployments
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

		d, err := svc.Create(projectID, req.Version, req.Commit, req.Environment, req.DeployedBy)
		if err != nil {
			slog.Error("failed to record deployment", "project_id", projectID, "error", err)
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}

		slog.Info("deployment recorded", "project_id", projectID, "version", d.Version, "environment", d.Environment)
		response.WriteJson(w, http.StatusCreated, d)
	}
}

// ListByProject returns all deployments for a project, newest first.
// GET /api/projects/{id}/deployments
func ListByProject(svc *Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		projectID := r.PathValue("id")
		if projectID == "" {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("missing project ID")))
			return
		}

		deployments, err := svc.ListByProject(projectID)
		if err != nil {
			slog.Error("failed to list deployments", "project_id", projectID, "error", err)
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}

		response.WriteJson(w, http.StatusOK, deployments)
	}
}

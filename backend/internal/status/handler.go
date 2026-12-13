package status

import (
	"log/slog"
	"net/http"

	"github.com/jjf2009/beacon/backend/internal/utils/response"
)

// GetPublicStatus returns aggregated, public-safe system status.
// GET /api/public/status
func GetPublicStatus(svc *Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		resp, err := svc.GetPublicStatus(r.Context())
		if err != nil {
			slog.Error("failed to get public status", "error", err)
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}

		response.WriteJson(w, http.StatusOK, resp)
	}
}

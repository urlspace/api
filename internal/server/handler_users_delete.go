package server

import (
	"net/http"

	"github.com/urlspace/api/internal/user"
	"uuid"
)

type usersDeleteResponse struct {
	Status string            `json:"status"`
	Data   responseUserAdmin `json:"data"`
}

func handleUsersDelete(svc *user.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			handleClientError(r.Context(), w, err, "invalid id parameter")
			return
		}

		u, err := svc.Delete(r.Context(), id)
		if err != nil {
			statusCode, errorMessage := user.MapErrorToHTTP(r.Context(), err)
			writeJSONError(w, statusCode, errorMessage)
			return
		}

		writeJSONSuccess(w, http.StatusOK, usersDeleteResponse{
			Status: "ok",
			Data:   newResponseUserAdmin(u),
		})
	}
}

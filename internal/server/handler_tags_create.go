package server

import (
	"encoding/json/v2"
	"net/http"

	"github.com/urlspace/api/internal/tag"
)

type tagCreateBody struct {
	Name string `json:"name"`
}

type tagCreateResponse struct {
	Status string      `json:"status"`
	Data   responseTag `json:"data"`
}

func handleTagsCreate(svc *tag.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, _ := getUserIDFromContext(r.Context())

		var body tagCreateBody
		if err := json.UnmarshalRead(r.Body, &body, json.RejectUnknownMembers(true)); err != nil {
			handleClientError(r.Context(), w, err, "invalid request body")
			return
		}

		t, err := svc.Create(r.Context(), tag.CreateParams{
			UserID: userID,
			Name:   body.Name,
		}, isUnlimitedFromContext(r.Context()))
		if err != nil {
			statusCode, errorMessage := tag.MapErrorToHTTP(r.Context(), err)
			writeJSONError(w, statusCode, errorMessage)
			return
		}

		writeJSONSuccess(w, http.StatusCreated, tagCreateResponse{
			Status: "ok",
			Data: responseTag{
				ID:        t.ID,
				Name:      t.Name,
				CreatedAt: t.CreatedAt,
				UpdatedAt: t.UpdatedAt,
			},
		})
	}
}

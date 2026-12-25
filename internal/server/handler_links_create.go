package server

import (
	"encoding/json/v2"
	"net/http"

	"github.com/urlspace/api/internal/uow"
	"uuid"
)

type linkCreateBody struct {
	Title        string   `json:"title"`
	URL          string   `json:"url"`
	Description  string   `json:"description"`
	CollectionID *string  `json:"collectionId"`
	Tags         []string `json:"tags"`
	Favourite    bool     `json:"favourite"`
	ForLater     bool     `json:"forLater"`
}

type linkCreateResponse struct {
	Status string       `json:"status"`
	Data   responseLink `json:"data"`
}

func handleLinksCreate(uowSvc *uow.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, _ := getUserIDFromContext(r.Context())

		var body linkCreateBody
		if err := json.UnmarshalRead(r.Body, &body, json.RejectUnknownMembers(true)); err != nil {
			handleClientError(r.Context(), w, err, "invalid request body")
			return
		}

		var collectionID *uuid.UUID
		if body.CollectionID != nil {
			collectionUUID, err := uuid.Parse(*body.CollectionID)
			if err != nil {
				handleClientError(r.Context(), w, err, "invalid collectionId")
				return
			}
			collectionID = &collectionUUID
		}

		result, err := uowSvc.CreateLink(r.Context(), uow.CreateLinkParams{
			UserID:       userID,
			Title:        body.Title,
			URL:          body.URL,
			Description:  body.Description,
			CollectionID: collectionID,
			Tags:         body.Tags,
			Favourite:    body.Favourite,
			ForLater:     body.ForLater,
			Unlimited:    isUnlimitedFromContext(r.Context()),
		})
		if err != nil {
			statusCode, errorMessage := uow.MapErrorToHTTP(r.Context(), err)
			writeJSONError(w, statusCode, errorMessage)
			return
		}

		writeJSONSuccess(w, http.StatusCreated, linkCreateResponse{
			Status: "ok",
			Data:   newResponseLink(result),
		})
	}
}

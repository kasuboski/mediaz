package server

import (
	"context"
	"errors"
	"net/http"

	"github.com/kasuboski/mediaz/pkg/manager"
	"github.com/kasuboski/mediaz/pkg/storage"
)

type metadataMatchRequest struct {
	TMDBID int64 `json:"tmdbID" validate:"required,gt=0,lte=2147483647"`
}

type metadataMatchResponse struct {
	ID     int64 `json:"id"`
	TMDBID int64 `json:"tmdbID"`
}

func (s Server) correctMetadataMatch(correct func(context.Context, int64, int64) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := s.parseURLInt64(w, r, "id")
		if !ok {
			return
		}
		var req metadataMatchRequest
		if !s.decodeJSON(w, r, &req) {
			return
		}
		if err := correct(r.Context(), id, req.TMDBID); err != nil {
			switch {
			case errors.Is(err, manager.ErrValidation):
				s.respondError(r, w, http.StatusBadRequest, err)
			case errors.Is(err, manager.ErrTMDBMatchNotFound):
				s.respondError(r, w, http.StatusNotFound, manager.ErrTMDBMatchNotFound)
			case errors.Is(err, storage.ErrMetadataInUse):
				s.respondError(r, w, http.StatusConflict, storage.ErrMetadataInUse)
			case errors.Is(err, storage.ErrMetadataNeededForDownload):
				s.respondError(r, w, http.StatusConflict, storage.ErrMetadataNeededForDownload)
			case errors.Is(err, manager.ErrTMDBMatchUnavailable):
				s.requestLogger(r).Warnw("metadata match load failed", "error", err)
				s.respondError(r, w, http.StatusBadGateway, manager.ErrTMDBMatchUnavailable)
			case isNotFound(err):
				s.respondError(r, w, http.StatusNotFound, errors.New("library item not found"))
			default:
				s.requestLogger(r).Errorw("metadata match update failed", "error", err)
				s.respondError(r, w, http.StatusInternalServerError, errors.New("could not update the library match"))
			}
			return
		}
		s.respond(r, w, http.StatusOK, metadataMatchResponse{ID: id, TMDBID: req.TMDBID})
	}
}

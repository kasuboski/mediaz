package manager

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/kasuboski/mediaz/pkg/storage"
	"github.com/kasuboski/mediaz/pkg/tmdb"
)

var ErrTMDBMatchNotFound = errors.New("selected title was not found on TMDB")
var ErrTMDBMatchUnavailable = errors.New("could not load the selected TMDB match")

func (m MediaManager) CorrectMovieMatch(ctx context.Context, movieID, tmdbID int64) error {
	if err := validateMatchIDs(movieID, tmdbID); err != nil {
		return err
	}
	if _, err := m.movieStorage.GetMovie(ctx, movieID); err != nil {
		return err
	}
	meta, err := m.GetMovieMetadata(ctx, tmdbID)
	if err != nil {
		return metadataMatchLoadError(err)
	}
	return m.movieStorage.ReplaceMovieMetadata(ctx, movieID, meta.ID)
}

func (m MediaManager) CorrectSeriesMatch(ctx context.Context, seriesID, tmdbID int64) error {
	if err := validateMatchIDs(seriesID, tmdbID); err != nil {
		return err
	}
	if _, err := m.seriesStorage.GetSeriesByID(ctx, seriesID); err != nil {
		return err
	}
	// A cached parent may predate atomic tree writes. Require a complete fetch
	// before deciding that an unmatched local ordinal really has no metadata.
	meta, err := m.RefreshSeriesMetadataFromTMDB(ctx, tmdbID)
	if err != nil {
		return metadataMatchLoadError(err)
	}
	unlock := storage.LockTVAdmission(seriesID)
	defer unlock()
	return m.seriesStorage.ReplaceSeriesMetadata(ctx, seriesID, meta.ID)
}

func validateMatchIDs(id, tmdbID int64) error {
	if id <= 0 || tmdbID <= 0 || tmdbID > math.MaxInt32 {
		return fmt.Errorf("%w: library ID must be positive and TMDB ID must be a positive 32-bit integer", ErrValidation)
	}
	return nil
}

func metadataMatchLoadError(err error) error {
	if errors.Is(err, tmdb.ErrTitleNotFound) {
		return ErrTMDBMatchNotFound
	}
	return fmt.Errorf("%w: %w", ErrTMDBMatchUnavailable, err)
}

package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"github.com/kasuboski/mediaz/pkg/storage"
	"github.com/kasuboski/mediaz/pkg/storage/sqlcdb"
	"github.com/mattn/go-sqlite3"
)

func (s *SQLite) ReplaceMovieMetadata(ctx context.Context, movieID, metadataID int64) error {
	return metadataMatchResult(s.Queries.ReplaceMovieMetadata(ctx, sqlcdb.ReplaceMovieMetadataParams{
		MovieID: movieID, MetadataID: sql.NullInt64{Int64: metadataID, Valid: true},
	}))
}

func (s *SQLite) ReplaceSeriesMetadata(ctx context.Context, seriesID, metadataID int64) error {
	return s.withTx(ctx, func(q *sqlcdb.Queries) error {
		err := metadataMatchResult(q.ReplaceSeriesMetadata(ctx, sqlcdb.ReplaceSeriesMetadataParams{
			SeriesID: seriesID, MetadataID: sql.NullInt64{Int64: metadataID, Valid: true},
		}))
		if err != nil {
			return err
		}
		// Both single and pack imports need season and episode metadata.
		// Don't remove either input mid-download.
		stranded, err := q.SeriesRemapWouldStrandDownload(ctx, sqlcdb.SeriesRemapWouldStrandDownloadParams{SeriesID: seriesID, MetadataID: metadataID})
		if err != nil {
			return err
		}
		if stranded {
			return storage.ErrMetadataNeededForDownload
		}
		// Ordinals describe the local files/selection. Only their metadata
		// changes; unmatched local rows stay intact with a NULL metadata link.
		if err := q.RemapSeasonMetadata(ctx, sqlcdb.RemapSeasonMetadataParams{SeriesID: seriesID, MetadataID: metadataID}); err != nil {
			return err
		}
		return q.RemapEpisodeMetadata(ctx, seriesID)
	})
}

func metadataMatchResult(rows int64, err error) error {
	var sqliteErr sqlite3.Error
	if errors.As(err, &sqliteErr) && sqliteErr.ExtendedCode == sqlite3.ErrConstraintUnique {
		return storage.ErrMetadataInUse
	}
	if err != nil {
		return err
	}
	if rows == 0 {
		return storage.ErrNotFound
	}
	return nil
}

package manager

import (
	"context"
	"database/sql"
	"math"
	"net/http"
	"testing"

	"github.com/kasuboski/mediaz/internal/testsupport/faketmdb"
	"github.com/kasuboski/mediaz/pkg/ptr"
	"github.com/kasuboski/mediaz/pkg/storage"
	"github.com/kasuboski/mediaz/pkg/storage/sqlcdb"
	"github.com/kasuboski/mediaz/pkg/tmdb"
	tmdbMocks "github.com/kasuboski/mediaz/pkg/tmdb/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestCorrectMetadataMatchLibraryBehavior(t *testing.T) {
	fake := faketmdb.New()
	fake.SetStatus("/3/movie/555", http.StatusBadGateway)
	fake.SetStatus("/3/tv/555", http.StatusBadGateway)
	m, ctx := fakeTMDBTVManager(t, fake)
	nullID := func(v int64) sql.NullInt64 { return sql.NullInt64{Int64: v, Valid: true} }

	movieMeta, err := m.GetMovieMetadata(ctx, 1002)
	require.NoError(t, err)
	movieID, err := m.movieStorage.CreateMovie(ctx, sqlcdb.Movie{QualityProfileID: 1, MovieMetadataID: nullID(movieMeta.ID)}, storage.MovieStateDiscovered)
	require.NoError(t, err)
	series, err := m.AddSeriesToLibrary(ctx, AddSeriesRequest{TMDBID: 2002, QualityProfileID: 4})
	require.NoError(t, err)
	seriesID := series.Series.ID

	for _, tc := range []struct {
		name         string
		correct      func(context.Context, int64, int64) error
		id, selected int64
	}{
		{"movie", m.CorrectMovieMatch, movieID, 1001},
		{"TV", m.CorrectSeriesMatch, seriesID, 2001},
	} {
		t.Run(tc.name, func(t *testing.T) {
			starting := len(fake.Requests())
			for _, input := range [][2]int64{{0, tc.selected}, {-1, tc.selected}, {tc.id, 0}, {tc.id, -1}, {tc.id, math.MaxInt32 + 1}} {
				require.ErrorIs(t, tc.correct(ctx, input[0], input[1]), ErrValidation)
			}
			require.ErrorIs(t, tc.correct(ctx, 10000000000, tc.selected), storage.ErrNotFound)
			require.Len(t, fake.Requests(), starting, "invalid/missing local records do not call TMDB")
			require.ErrorIs(t, tc.correct(ctx, tc.id, math.MaxInt32), ErrTMDBMatchNotFound)
			require.ErrorIs(t, tc.correct(ctx, tc.id, 555), ErrTMDBMatchUnavailable)
			require.NoError(t, tc.correct(ctx, tc.id, tc.selected))
			calls := len(fake.Requests())
			require.NoError(t, tc.correct(ctx, tc.id, tc.selected))
			require.Len(t, fake.Requests(), calls, "the selected match may be served from cache")
		})
	}
	movie, err := m.GetMovieDetailByTMDBID(ctx, 1001)
	require.NoError(t, err)
	require.Equal(t, "The Glass Harbor", movie.Title)
	require.Equal(t, ptr.To(movieID), movie.ID)
	tv, err := m.GetTVDetailByTMDBID(ctx, 2001)
	require.NoError(t, err)
	require.Equal(t, "Lanterns at Low Tide", tv.Title)
	require.Equal(t, ptr.To(seriesID), tv.ID)
}

func TestCorrectMetadataMatchRejectsMismatchedTMDBDetails(t *testing.T) {
	m, ctx := fakeTMDBTVManager(t, faketmdb.New())
	movieID, err := m.movieStorage.CreateMovie(ctx, sqlcdb.Movie{QualityProfileID: 1}, storage.MovieStateMissing)
	require.NoError(t, err)
	seriesID, err := m.seriesStorage.CreateSeries(ctx, sqlcdb.Series{QualityProfileID: 4}, storage.SeriesStateMissing)
	require.NoError(t, err)
	mock := tmdbMocks.NewMockITmdb(gomock.NewController(t))
	m.metadataService.tmdb = mock
	mock.EXPECT().GetMovieDetails(ctx, 500).Return(&tmdb.MediaDetails{ID: 501, Title: ptr.To("Wrong result")}, nil)
	mock.EXPECT().GetSeriesDetails(ctx, 500).Return(&tmdb.SeriesDetails{ID: 501, Name: "Wrong result", FirstAirDate: "2020-01-01"}, nil)
	mock.EXPECT().GetMovieDetails(ctx, 502).Return(&tmdb.MediaDetails{ID: 502}, nil)
	mock.EXPECT().GetMovieDetails(ctx, 503).Return(&tmdb.MediaDetails{ID: 503, Title: ptr.To("")}, nil)
	mock.EXPECT().GetMovieDetails(ctx, 504).Return(&tmdb.MediaDetails{ID: 504, Title: ptr.To("No runtime yet")}, nil)
	mock.EXPECT().GetSeriesDetails(ctx, 502).Return(&tmdb.SeriesDetails{ID: 502}, nil)

	require.ErrorIs(t, m.CorrectMovieMatch(ctx, movieID, 500), ErrTMDBMatchUnavailable)
	require.ErrorIs(t, m.CorrectSeriesMatch(ctx, seriesID, 500), ErrTMDBMatchUnavailable)
	require.ErrorIs(t, m.CorrectMovieMatch(ctx, movieID, 502), ErrTMDBMatchUnavailable)
	require.ErrorIs(t, m.CorrectMovieMatch(ctx, movieID, 503), ErrTMDBMatchUnavailable)
	require.ErrorIs(t, m.CorrectSeriesMatch(ctx, seriesID, 502), ErrTMDBMatchUnavailable)
	_, err = m.movieMetaStorage.GetMovieMetadataByTmdbID(ctx, 501)
	require.ErrorIs(t, err, storage.ErrNotFound, "mismatched upstream response did not poison the cache")
	_, err = m.seriesMetaStorage.GetSeriesMetadataByTmdbID(ctx, 501)
	require.ErrorIs(t, err, storage.ErrNotFound)
	movie, err := m.movieStorage.GetMovie(ctx, movieID)
	require.NoError(t, err)
	require.False(t, movie.Movie.MovieMetadataID.Valid)
	series, err := m.seriesStorage.GetSeriesByID(ctx, seriesID)
	require.NoError(t, err)
	require.False(t, series.Series.SeriesMetadataID.Valid)
	require.NoError(t, m.CorrectMovieMatch(ctx, movieID, 504))
	meta, err := m.movieMetaStorage.GetMovieMetadataByTmdbID(ctx, 504)
	require.NoError(t, err)
	require.Equal(t, sqlcdb.MovieMetadatum{ID: meta.ID, TmdbID: 504, Title: "No runtime yet"}, meta)
}

func TestRefreshSeriesEpisodesDoesNotReapplyStaleMatch(t *testing.T) {
	m, ctx := fakeTMDBTVManager(t, faketmdb.New())
	old, err := m.GetSeriesMetadata(ctx, 2001)
	require.NoError(t, err)
	id, err := m.seriesStorage.CreateSeries(ctx, sqlcdb.Series{
		SeriesMetadataID: sql.NullInt64{Int64: old.ID, Valid: true}, QualityProfileID: 4, MonitorNewSeasons: 1,
	}, storage.SeriesStateDiscovered)
	require.NoError(t, err)
	stale, err := m.seriesStorage.GetSeriesByID(ctx, id)
	require.NoError(t, err)
	require.NoError(t, m.CorrectSeriesMatch(ctx, id, 2002))
	require.NoError(t, m.refreshSeriesEpisodes(ctx, stale.Series, *old, nil))
	seasons, err := m.seriesStorage.ListSeasons(ctx, storage.SeasonFilter{SeriesID: &id})
	require.NoError(t, err)
	require.Empty(t, seasons, "outdated refresh did not create children of the previous match")
}

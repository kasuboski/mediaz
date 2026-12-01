package manager

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"net/http"
	"testing"

	"github.com/kasuboski/mediaz/internal/testsupport/faketmdb"
	"github.com/kasuboski/mediaz/pkg/download"
	downloadMocks "github.com/kasuboski/mediaz/pkg/download/mocks"
	"github.com/kasuboski/mediaz/pkg/library"
	libraryMocks "github.com/kasuboski/mediaz/pkg/library/mocks"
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
	movieID, err := m.movieStorage.CreateMovie(ctx, sqlcdb.Movie{QualityProfileID: 1, MovieMetadataID: nullID(movieMeta.ID), Monitored: 1, Path: sql.NullString{String: "Movie folder", Valid: true}}, storage.MovieStateDiscovered)
	require.NoError(t, err)
	series, err := m.AddSeriesToLibrary(ctx, AddSeriesRequest{TMDBID: 2002, QualityProfileID: 4})
	require.NoError(t, err)
	seriesID := series.Series.ID

	movieRow, err := m.movieStorage.GetMovie(ctx, movieID)
	require.NoError(t, err)
	movieBefore, err := m.GetMovieDetailByTMDBID(ctx, 1002)
	require.NoError(t, err)
	movieWant, err := m.GetMovieDetailByTMDBID(ctx, 1001)
	require.NoError(t, err)
	tvBefore, err := m.GetTVDetailByTMDBID(ctx, 2002)
	require.NoError(t, err)
	tvWant, err := m.GetTVDetailByTMDBID(ctx, 2001)
	require.NoError(t, err)

	for _, tc := range []struct {
		name            string
		correct         func(context.Context, int64, int64) error
		id, selected    int64
		assertUnchanged func(t *testing.T)
	}{
		{"movie", m.CorrectMovieMatch, movieID, 1001, func(t *testing.T) {
			detail, err := m.GetMovieDetailByTMDBID(ctx, 1002)
			require.NoError(t, err)
			require.Equal(t, movieBefore, detail)
			row, err := m.movieStorage.GetMovie(ctx, movieID)
			require.NoError(t, err)
			require.Equal(t, movieRow, row)
		}},
		{"TV", m.CorrectSeriesMatch, seriesID, 2001, func(t *testing.T) {
			detail, err := m.GetTVDetailByTMDBID(ctx, 2002)
			require.NoError(t, err)
			require.Equal(t, tvBefore, detail)
			row, err := m.seriesStorage.GetSeriesByID(ctx, seriesID)
			require.NoError(t, err)
			require.Equal(t, *series, row)
		}},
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
			tc.assertUnchanged(t)
			require.NoError(t, tc.correct(ctx, tc.id, tc.selected))
			require.NoError(t, tc.correct(ctx, tc.id, tc.selected), "reapplying the selected match is safe")
		})
	}
	movie, err := m.GetMovieDetailByTMDBID(ctx, 1001)
	require.NoError(t, err)
	movieWant.ID, movieWant.Path, movieWant.LibraryStatus = movieBefore.ID, movieBefore.Path, movieBefore.LibraryStatus
	movieWant.QualityProfileID, movieWant.Monitored = movieBefore.QualityProfileID, movieBefore.Monitored
	require.Equal(t, movieWant, movie)
	movieTarget, err := m.movieMetaStorage.GetMovieMetadataByTmdbID(ctx, 1001)
	require.NoError(t, err)
	movieRow.Movie.MovieMetadataID = nullID(movieTarget.ID)
	gotMovie, err := m.movieStorage.GetMovie(ctx, movieID)
	require.NoError(t, err)
	require.Equal(t, movieRow, gotMovie)

	tv, err := m.GetTVDetailByTMDBID(ctx, 2001)
	require.NoError(t, err)
	tvWant.ID, tvWant.Path, tvWant.LibraryStatus = tvBefore.ID, tvBefore.Path, tvBefore.LibraryStatus
	tvWant.QualityProfileID, tvWant.Monitored, tvWant.MonitorNewSeasons = tvBefore.QualityProfileID, tvBefore.Monitored, tvBefore.MonitorNewSeasons
	for i, preview := range tvWant.Seasons {
		season := &tvBefore.Seasons[i]
		season.TMDBID, season.Title, season.Overview, season.AirDate = preview.TMDBID, preview.Title, preview.Overview, preview.AirDate
		for j, episode := range preview.Episodes {
			child := &season.Episodes[j]
			child.TMDBID, child.Title, child.Overview, child.AirDate = episode.TMDBID, episode.Title, episode.Overview, episode.AirDate
			child.Runtime, child.StillPath = episode.Runtime, episode.StillPath
		}
	}
	tvWant.Seasons = tvBefore.Seasons
	require.Equal(t, tvWant, tv)
	tvTarget, err := m.seriesMetaStorage.GetSeriesMetadataByTmdbID(ctx, 2001)
	require.NoError(t, err)
	series.Series.SeriesMetadataID = nullID(tvTarget.ID)
	gotSeries, err := m.seriesStorage.GetSeriesByID(ctx, seriesID)
	require.NoError(t, err)
	require.Equal(t, *series, gotSeries)
}

func TestCorrectSeriesMatchRejectsIncompleteCachedTarget(t *testing.T) {
	fake := faketmdb.New()
	m, ctx := fakeTMDBTVManager(t, fake)
	series, err := m.AddSeriesToLibrary(ctx, AddSeriesRequest{TMDBID: 2002, QualityProfileID: 4})
	require.NoError(t, err)
	before, err := m.GetTVDetailByTMDBID(ctx, 2002)
	require.NoError(t, err)
	_, err = m.seriesMetaStorage.CreateSeriesMetadata(ctx, sqlcdb.SeriesMetadatum{TmdbID: 2001, Title: "Incomplete cached title"})
	require.NoError(t, err)

	seasonPath := "/3/tv/2001/season/1"
	fake.SetStatus(seasonPath, http.StatusServiceUnavailable)
	require.ErrorIs(t, m.CorrectSeriesMatch(ctx, series.Series.ID, 2001), ErrTMDBMatchUnavailable)
	unchanged, err := m.GetTVDetailByTMDBID(ctx, 2002)
	require.NoError(t, err)
	require.Equal(t, before, unchanged)

	fake.SetStatus(seasonPath, 0)
	require.NoError(t, m.CorrectSeriesMatch(ctx, series.Series.ID, 2001))
	got, err := m.GetTVDetailByTMDBID(ctx, 2001)
	require.NoError(t, err)
	require.Equal(t, int64(20011), got.Seasons[1].TMDBID)
	require.Equal(t, before.Seasons[1].Episodes[0].ID, got.Seasons[1].Episodes[0].ID)
}

func TestCorrectSeriesMatchIgnoresObsoleteCachedChildren(t *testing.T) {
	for _, tc := range []struct {
		name            string
		season, episode int64
		pack            bool
	}{
		{name: "obsolete season", season: 9, episode: 1, pack: true},
		{name: "obsolete episode", season: 1, episode: 9},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, ctx := fakeTMDBTVManager(t, faketmdb.New())
			nullID := func(id int64) sql.NullInt64 { return sql.NullInt64{Int64: id, Valid: true} }
			old, err := m.GetSeriesMetadata(ctx, 2002)
			require.NoError(t, err)
			target, err := m.GetSeriesMetadata(ctx, 2001)
			require.NoError(t, err)
			meta := m.seriesMetaStorage
			originalSeason, err := meta.GetSeasonMetadataByTmdbID(ctx, 20021)
			require.NoError(t, err)
			oldSeason := originalSeason.ID
			if tc.pack {
				oldSeason, err = meta.CreateSeasonMetadata(ctx, sqlcdb.SeasonMetadatum{SeriesMetadataID: old.ID, TmdbID: 99001, Number: tc.season})
				require.NoError(t, err)
			}
			oldEpisode, err := meta.CreateEpisodeMetadata(ctx, sqlcdb.EpisodeMetadatum{SeasonMetadataID: oldSeason, TmdbID: 99002, Number: tc.episode})
			require.NoError(t, err)
			targetSeason, err := meta.GetSeasonMetadataByTmdbID(ctx, 20011)
			require.NoError(t, err)
			if tc.pack {
				staleSeason, err := meta.CreateSeasonMetadata(ctx, sqlcdb.SeasonMetadatum{SeriesMetadataID: target.ID, TmdbID: 99003, Number: tc.season})
				require.NoError(t, err)
				targetSeason, err = meta.GetSeasonMetadataByID(ctx, staleSeason)
				require.NoError(t, err)
			}
			staleEpisode, err := meta.CreateEpisodeMetadata(ctx, sqlcdb.EpisodeMetadatum{SeasonMetadataID: targetSeason.ID, TmdbID: 99004, Number: tc.episode})
			require.NoError(t, err)
			cachedEpisode, err := meta.GetEpisodeMetadataByID(ctx, staleEpisode)
			require.NoError(t, err)

			store := m.seriesStorage
			id, err := store.CreateSeries(ctx, sqlcdb.Series{SeriesMetadataID: nullID(old.ID), QualityProfileID: 4}, storage.SeriesStateDiscovered)
			require.NoError(t, err)
			seasonID, err := store.CreateSeason(ctx, sqlcdb.Season{SeriesID: id, SeasonNumber: tc.season, SeasonMetadataID: nullID(oldSeason)}, storage.SeasonStateMissing)
			require.NoError(t, err)
			episodeID, err := store.CreateEpisode(ctx, sqlcdb.Episode{SeasonID: seasonID, EpisodeNumber: tc.episode, EpisodeMetadataID: nullID(oldEpisode)}, storage.EpisodeStateMissing)
			require.NoError(t, err)
			dc, err := m.CreateDownloadClient(ctx, AddDownloadClientRequest{DownloadClient: sqlcdb.DownloadClient{Type: "torrent", Implementation: "transmission", Host: "localhost", Scheme: "http"}})
			require.NoError(t, err)
			const job = "existing-download"
			require.NoError(t, store.UpdateEpisodeState(ctx, episodeID, storage.EpisodeStateDownloading, &storage.TransitionStateMetadata{
				DownloadID: ptr.To(job), DownloadClientID: &dc.ID, IsEntireSeasonDownload: &tc.pack,
			}))
			beforeSeries, err := store.GetSeriesByID(ctx, id)
			require.NoError(t, err)
			beforeSeason, err := store.GetSeasonByID(ctx, seasonID)
			require.NoError(t, err)
			beforeEpisode, err := store.GetEpisodeByID(ctx, episodeID)
			require.NoError(t, err)
			require.ErrorIs(t, m.CorrectSeriesMatch(ctx, id, 2001), storage.ErrMetadataNeededForDownload)
			unchangedSeries, err := store.GetSeriesByID(ctx, id)
			require.NoError(t, err)
			require.Equal(t, beforeSeries, unchangedSeries)
			unchangedSeason, err := store.GetSeasonByID(ctx, seasonID)
			require.NoError(t, err)
			require.Equal(t, beforeSeason, unchangedSeason)
			unchangedEpisode, err := store.GetEpisodeByID(ctx, episodeID)
			require.NoError(t, err)
			require.Equal(t, beforeEpisode, unchangedEpisode)

			ctrl := gomock.NewController(t)
			client := downloadMocks.NewMockDownloadClient(ctrl)
			factory := downloadMocks.NewMockFactory(ctrl)
			lib := libraryMocks.NewMockLibrary(ctrl)
			m.downloadClientService.factory, m.library = factory, lib
			filePath := fmt.Sprintf("Show.S%02dE%02d.mkv", tc.season, tc.episode)
			factory.EXPECT().NewDownloadClient(dc).Return(client, nil)
			client.EXPECT().Get(ctx, download.GetRequest{ID: job}).Return(download.Status{Done: true, FilePaths: []string{filePath}}, nil)
			lib.EXPECT().AddEpisode(ctx, old.Title, tc.season, filePath).Return(library.EpisodeFile{RelativePath: filePath, Size: 123}, nil)
			require.NoError(t, m.ReconcileDownloadingSeries(ctx, newReconcileSnapshot(nil, []sqlcdb.DownloadClient{dc})))
			imported, err := store.GetEpisodeByID(ctx, episodeID)
			require.NoError(t, err)
			require.Equal(t, string(storage.EpisodeStateDownloaded), imported.State.String)
			require.True(t, imported.Episode.EpisodeFileID.Valid)

			require.NoError(t, m.CorrectSeriesMatch(ctx, id, 2001))
			gotSeason, err := store.GetSeasonByID(ctx, seasonID)
			require.NoError(t, err)
			if tc.pack {
				beforeSeason.Season.SeasonMetadataID = sql.NullInt64{}
			} else {
				beforeSeason.Season.SeasonMetadataID = nullID(targetSeason.ID)
			}
			require.Equal(t, beforeSeason, gotSeason)
			gotEpisode, err := store.GetEpisodeByID(ctx, episodeID)
			require.NoError(t, err)
			imported.Episode.EpisodeMetadataID = sql.NullInt64{}
			require.Equal(t, imported, gotEpisode)
			retainedEpisode, err := meta.GetEpisodeMetadataByID(ctx, staleEpisode)
			require.NoError(t, err)
			require.Equal(t, cachedEpisode, retainedEpisode)
			if tc.pack {
				retainedSeason, err := meta.GetSeasonMetadataByID(ctx, targetSeason.ID)
				require.NoError(t, err)
				require.Equal(t, targetSeason, retainedSeason)
			}
		})
	}
}

func TestDiscoveredEpisodeReconcileDiscardsPreCorrectionLink(t *testing.T) {
	m, ctx := fakeTMDBTVManager(t, faketmdb.New())
	series, err := m.AddSeriesToLibrary(ctx, AddSeriesRequest{TMDBID: 2002, QualityProfileID: 4})
	require.NoError(t, err)
	seasons, err := m.seriesStorage.ListSeasons(ctx, storage.SeasonFilter{SeriesID: &series.Series.ID})
	require.NoError(t, err)
	season := seasons[1].Season
	metaID, err := m.seriesMetaStorage.CreateEpisodeMetadata(ctx, sqlcdb.EpisodeMetadatum{SeasonMetadataID: season.SeasonMetadataID.Int64, TmdbID: 99999, Number: 99})
	require.NoError(t, err)
	id, err := m.seriesStorage.CreateEpisode(ctx, sqlcdb.Episode{SeasonID: season.ID, EpisodeNumber: 99, EpisodeMetadataID: sql.NullInt64{Int64: metaID, Valid: true}}, storage.EpisodeStateDiscovered)
	require.NoError(t, err)
	stale, err := m.seriesStorage.GetEpisodeByID(ctx, id)
	require.NoError(t, err)

	// Reconciliation has snapshotted the episode; correction wins the lock.
	require.NoError(t, m.CorrectSeriesMatch(ctx, series.Series.ID, 2001))
	require.NoError(t, m.reconcileDiscoveredEpisode(ctx, newReconcileSnapshot(nil, nil), episodeListRow(stale)))
	got, err := m.seriesStorage.GetEpisodeByID(ctx, id)
	require.NoError(t, err)
	stale.Episode.EpisodeMetadataID = sql.NullInt64{}
	require.Equal(t, stale, got, "an unlinked episode must remain discovered")
}

func TestCorrectMetadataMatchRejectsMismatchedTMDBDetails(t *testing.T) {
	m, ctx := fakeTMDBTVManager(t, faketmdb.New())
	movieID, err := m.movieStorage.CreateMovie(ctx, sqlcdb.Movie{QualityProfileID: 1}, storage.MovieStateMissing)
	require.NoError(t, err)
	seriesID, err := m.seriesStorage.CreateSeries(ctx, sqlcdb.Series{QualityProfileID: 4}, storage.SeriesStateMissing)
	require.NoError(t, err)
	movieBefore, err := m.movieStorage.GetMovie(ctx, movieID)
	require.NoError(t, err)
	seriesBefore, err := m.seriesStorage.GetSeriesByID(ctx, seriesID)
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
	require.Equal(t, movieBefore, movie)
	series, err := m.seriesStorage.GetSeriesByID(ctx, seriesID)
	require.NoError(t, err)
	require.Equal(t, seriesBefore, series)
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

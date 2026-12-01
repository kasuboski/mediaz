package sqlite

import (
	"context"
	"database/sql"
	"testing"

	"github.com/kasuboski/mediaz/pkg/storage"
	"github.com/kasuboski/mediaz/pkg/storage/sqlcdb"
	"github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/require"
)

func TestReplaceMovieMetadataPreservesLibraryRecord(t *testing.T) {
	ctx := context.Background()
	s, err := New(ctx, ":memory:")
	require.NoError(t, err)
	old, err := s.CreateMovieMetadata(ctx, sqlcdb.MovieMetadatum{TmdbID: 501, Title: "Old movie"})
	require.NoError(t, err)
	target, err := s.CreateMovieMetadata(ctx, sqlcdb.MovieMetadatum{TmdbID: 502, Title: "Correct movie"})
	require.NoError(t, err)
	file, err := s.CreateMovieFile(ctx, sqlcdb.MovieFile{RelativePath: sql.NullString{String: "Existing/Movie.mkv", Valid: true}, Size: 2048})
	require.NoError(t, err)
	id, err := s.CreateMovie(ctx, sqlcdb.Movie{
		MovieMetadataID: matchID(old), MovieFileID: matchID(file), Monitored: 1, QualityProfileID: 1,
		Path: sql.NullString{String: "Existing", Valid: true},
	}, storage.MovieStateDiscovered)
	require.NoError(t, err)
	before, err := s.GetMovie(ctx, id)
	require.NoError(t, err)
	other, err := s.CreateMovie(ctx, sqlcdb.Movie{QualityProfileID: 1}, storage.MovieStateMissing)
	require.NoError(t, err)
	otherBefore, err := s.GetMovie(ctx, other)
	require.NoError(t, err)

	require.ErrorIs(t, s.ReplaceMovieMetadata(ctx, 999, target), storage.ErrNotFound)
	var constraint sqlite3.Error
	require.ErrorAs(t, s.ReplaceMovieMetadata(ctx, id, 999), &constraint)
	require.Equal(t, sqlite3.ErrConstraintForeignKey, constraint.ExtendedCode, "only a duplicate match is an ownership conflict")
	require.NoError(t, s.ReplaceMovieMetadata(ctx, id, target))
	require.NoError(t, s.LinkMovieMetadata(ctx, id, old), "late discovery must not replace a manual correction")
	require.ErrorIs(t, s.ReplaceMovieMetadata(ctx, other, target), storage.ErrMetadataInUse)
	after, err := s.GetMovie(ctx, id)
	require.NoError(t, err)
	before.Movie.MovieMetadataID = matchID(target)
	require.Equal(t, before, after)
	otherAfter, err := s.GetMovie(ctx, other)
	require.NoError(t, err)
	require.Equal(t, otherBefore, otherAfter)
}

func TestReplaceSeriesMetadataRemapsExistingOrdinalsAtomically(t *testing.T) {
	ctx := context.Background()
	db, err := New(ctx, ":memory:")
	require.NoError(t, err)
	s := db.(*SQLite)
	createSeasonMeta := func(parent, tmdbID, number int64) int64 {
		id, err := s.CreateSeasonMetadata(ctx, sqlcdb.SeasonMetadatum{SeriesMetadataID: parent, TmdbID: tmdbID, Number: number})
		require.NoError(t, err)
		return id
	}
	createEpisodeMeta := func(parent, tmdbID, number int64) int64 {
		id, err := s.CreateEpisodeMetadata(ctx, sqlcdb.EpisodeMetadatum{SeasonMetadataID: parent, TmdbID: tmdbID, Number: number})
		require.NoError(t, err)
		return id
	}
	old, err := s.CreateSeriesMetadata(ctx, sqlcdb.SeriesMetadatum{TmdbID: 900, Title: "Old series"})
	require.NoError(t, err)
	fresh := sqlcdb.SeriesMetadatum{TmdbID: 901, Title: "Fresh title"}
	freshSeasons := []storage.SeasonMetadataTree{
		{Season: sqlcdb.SeasonMetadatum{TmdbID: 9010, Number: 0}, Episodes: []sqlcdb.EpisodeMetadatum{{TmdbID: 90101, Number: 1}, {TmdbID: 90102, Number: 2}}},
		{Season: sqlcdb.SeasonMetadatum{TmdbID: 9011, Number: 1}}, // New metadata has no local row yet.
	}
	cached := fresh
	cached.Title = "Cached title"
	cached, err = s.SaveSeriesMetadataTree(ctx, cached, freshSeasons)
	require.NoError(t, err)
	replace := func(id int64) error { return s.ReplaceSeriesMetadata(ctx, id, fresh, freshSeasons) }
	assertCacheUnchanged := func() {
		t.Helper()
		got, err := s.GetSeriesMetadataByID(ctx, cached.ID)
		require.NoError(t, err)
		require.Equal(t, cached, got)
	}
	oldSpecials := createSeasonMeta(old, 9000, 0)
	oldSeason := createSeasonMeta(old, 9002, 2)
	oldEpisode := createEpisodeMeta(oldSpecials, 90001, 1)
	oldUnmatchedEpisode := createEpisodeMeta(oldSpecials, 90002, 8)
	createSeasonMeta(cached.ID, 9012, 2) // Cached obsolete season must not satisfy the import guard.
	targetSpecials, err := s.GetSeasonMetadataByTmdbID(ctx, 9010)
	require.NoError(t, err)
	targetEpisode, err := s.GetEpisodeMetadataByTmdbID(ctx, 90101)
	require.NoError(t, err)
	file, err := s.CreateEpisodeFile(ctx, sqlcdb.EpisodeFile{RelativePath: sql.NullString{String: "Existing/s00e01.mkv", Valid: true}, Size: 123})
	require.NoError(t, err)
	id, err := s.CreateSeriesTree(ctx, sqlcdb.Series{
		SeriesMetadataID: matchID(old), Monitored: 1, QualityProfileID: 4, MonitorNewSeasons: 1,
		Path: sql.NullString{String: "Existing", Valid: true},
	}, storage.SeriesStateDiscovered, []sqlcdb.Season{
		{SeasonNumber: 0, SeasonMetadataID: matchID(oldSpecials), Monitored: 1, QualityProfileID: matchID(5)},
		{SeasonNumber: 2, SeasonMetadataID: matchID(oldSeason)},
	}, [][]sqlcdb.Episode{{
		{EpisodeNumber: 1, EpisodeMetadataID: matchID(oldEpisode), EpisodeFileID: matchID(file), Monitored: 1, QualityProfileID: matchID(5)},
		{EpisodeNumber: 8, EpisodeMetadataID: matchID(oldUnmatchedEpisode)},
	}, nil})
	require.NoError(t, err)
	get := func() (sqlcdb.GetSeriesRow, []sqlcdb.ListSeasonsRow, []sqlcdb.ListEpisodesRow) {
		t.Helper()
		series, err := s.GetSeriesByID(ctx, id)
		require.NoError(t, err)
		seasons, err := s.ListSeasons(ctx, storage.SeasonFilter{SeriesID: &id})
		require.NoError(t, err)
		require.Len(t, seasons, 2)
		episodes, err := s.ListEpisodes(ctx, storage.EpisodeFilter{SeasonID: &seasons[0].Season.ID})
		require.NoError(t, err)
		require.Len(t, episodes, 2)
		return series, seasons, episodes
	}
	before, seasons, episodes := get()

	_, err = s.db.ExecContext(ctx, `CREATE TRIGGER block_child BEFORE INSERT ON episode_metadata BEGIN SELECT RAISE(ABORT, 'blocked child'); END`)
	require.NoError(t, err)
	err = replace(id)
	require.ErrorIs(t, err, storage.ErrSaveSeriesMetadataTree)
	require.ErrorContains(t, err, "blocked child")
	assertCacheUnchanged()
	got, gotSeasons, gotEpisodes := get()
	require.Equal(t, before, got)
	require.Equal(t, seasons, gotSeasons)
	require.Equal(t, episodes, gotEpisodes)
	_, err = s.db.ExecContext(ctx, `DROP TRIGGER block_child`)
	require.NoError(t, err)

	for _, tc := range []struct{ table, column string }{{"season", "season_metadata_id"}, {"episode", "episode_metadata_id"}} {
		// A failure anywhere after the parent update must roll back the whole match.
		_, err := s.db.ExecContext(ctx, `CREATE TRIGGER block_remap BEFORE UPDATE OF `+tc.column+` ON `+tc.table+`
			BEGIN SELECT RAISE(ABORT, 'blocked remap'); END`)
		require.NoError(t, err)
		require.ErrorContains(t, replace(id), "blocked remap")
		assertCacheUnchanged()
		got, gotSeasons, gotEpisodes := get()
		require.Equal(t, before, got)
		require.Equal(t, seasons, gotSeasons)
		require.Equal(t, episodes, gotEpisodes)
		_, err = s.db.ExecContext(ctx, `DROP TRIGGER block_remap`)
		require.NoError(t, err)
	}

	require.ErrorIs(t, replace(999), storage.ErrNotFound)
	assertCacheUnchanged()
	clientID, err := s.CreateDownloadClient(ctx, sqlcdb.DownloadClient{Type: "torrent", Implementation: "transmission", Host: "localhost", Scheme: "http"})
	require.NoError(t, err)
	downloadID, pack := "active-download", true
	seasonOnlyID, err := s.CreateEpisode(ctx, sqlcdb.Episode{SeasonID: seasons[1].Season.ID, EpisodeNumber: 1}, storage.EpisodeStateMissing)
	require.NoError(t, err)
	active := &storage.TransitionStateMetadata{DownloadClientID: &clientID, DownloadID: &downloadID, IsEntireSeasonDownload: &pack}
	unmatchedID := episodes[1].Episode.ID
	require.NoError(t, s.UpdateEpisodeState(ctx, unmatchedID, storage.EpisodeStateDownloading, active))
	before, seasons, episodes = get()
	require.ErrorIs(t, replace(id), storage.ErrMetadataNeededForDownload, "season-pack file matching also needs episode metadata")
	assertCacheUnchanged()
	rejected, rejectedSeasons, rejectedEpisodes := get()
	require.Equal(t, before, rejected)
	require.Equal(t, seasons, rejectedSeasons)
	require.Equal(t, episodes, rejectedEpisodes)
	require.NoError(t, s.UpdateEpisodeState(ctx, unmatchedID, storage.EpisodeStateDownloaded, nil))
	require.NoError(t, s.UpdateEpisodeState(ctx, seasonOnlyID, storage.EpisodeStateDownloading, active))
	require.ErrorIs(t, replace(id), storage.ErrMetadataNeededForDownload, "the pack also needs its season metadata")
	assertCacheUnchanged()
	require.NoError(t, s.UpdateEpisodeState(ctx, seasonOnlyID, storage.EpisodeStateDownloaded, nil))
	pack = false
	require.NoError(t, s.UpdateEpisodeState(ctx, episodes[0].Episode.ID, storage.EpisodeStateDownloading, active))
	before, seasons, episodes = get()
	require.NoError(t, replace(id), "does not block an active episode whose metadata can be remapped")
	updated, err := s.GetSeriesMetadataByID(ctx, cached.ID)
	require.NoError(t, err)
	require.True(t, updated.LastInfoSync.Valid)
	cached.Title = fresh.Title
	cached.LastInfoSync = updated.LastInfoSync
	require.Equal(t, cached, updated)
	require.NoError(t, s.LinkSeriesMetadata(ctx, id, old), "late discovery cannot overwrite the corrected series")
	got, gotSeasons, gotEpisodes = get()
	before.Series.SeriesMetadataID = matchID(cached.ID)
	seasons[0].Season.SeasonMetadataID = matchID(targetSpecials.ID)
	seasons[1].Season.SeasonMetadataID = sql.NullInt64{}
	episodes[0].Episode.EpisodeMetadataID = matchID(targetEpisode.ID)
	episodes[1].Episode.EpisodeMetadataID = sql.NullInt64{}
	require.Equal(t, before, got)
	require.Equal(t, seasons, gotSeasons)
	require.Equal(t, episodes, gotEpisodes)
}

func TestSaveSeriesMetadataTreeRollsBackFailedChild(t *testing.T) {
	ctx := context.Background()
	db, err := New(ctx, ":memory:")
	require.NoError(t, err)
	s := db.(*SQLite)
	series := sqlcdb.SeriesMetadatum{TmdbID: 91, Title: "Target series"}
	seasons := []storage.SeasonMetadataTree{{Season: sqlcdb.SeasonMetadatum{TmdbID: 910, Number: 1}, Episodes: []sqlcdb.EpisodeMetadatum{{TmdbID: 9101, Number: 1}}}}
	_, err = s.db.ExecContext(ctx, `CREATE TRIGGER block_child BEFORE INSERT ON episode_metadata BEGIN SELECT RAISE(ABORT, 'blocked episode'); END`)
	require.NoError(t, err)
	_, err = s.SaveSeriesMetadataTree(ctx, series, seasons)
	require.ErrorContains(t, err, "blocked episode")
	_, err = s.GetSeriesMetadataByTmdbID(ctx, 91)
	require.ErrorIs(t, err, storage.ErrNotFound)
	_, err = s.GetSeasonMetadataByTmdbID(ctx, 910)
	require.ErrorIs(t, err, storage.ErrNotFound)
	_, err = s.db.ExecContext(ctx, `DROP TRIGGER block_child`)
	require.NoError(t, err)
	_, err = s.SaveSeriesMetadataTree(ctx, series, seasons)
	require.NoError(t, err)
	_, err = s.GetEpisodeMetadataByTmdbID(ctx, 9101)
	require.NoError(t, err)
}

func matchID(id int64) sql.NullInt64 { return sql.NullInt64{Int64: id, Valid: true} }

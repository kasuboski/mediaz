package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"github.com/kasuboski/mediaz/config"
	"github.com/kasuboski/mediaz/internal/testsupport/faketmdb"
	"github.com/kasuboski/mediaz/pkg/manager"
	"github.com/kasuboski/mediaz/pkg/storage"
	"github.com/kasuboski/mediaz/pkg/storage/sqlcdb"
	"github.com/kasuboski/mediaz/pkg/storage/sqlite"
	"github.com/kasuboski/mediaz/pkg/tmdb"
	"github.com/stretchr/testify/require"
)

func TestCorrectMetadataMatchHTTP(t *testing.T) {
	ctx := context.Background()
	fake := faketmdb.New()
	fake.SetStatus("/3/movie/555", http.StatusServiceUnavailable)
	fake.SetStatus("/3/tv/555", http.StatusServiceUnavailable)
	upstream := httptest.NewServer(fake)
	defer upstream.Close()
	tmdbClient, err := tmdb.New(upstream.URL, "fake-token")
	require.NoError(t, err)
	store, err := sqlite.New(ctx, ":memory:")
	require.NoError(t, err)
	mgr := manager.New(tmdbClient, nil, nil, store, nil, config.Manager{}, config.Config{})
	s := newTestServer(withManager(mgr))
	router := mux.NewRouter()
	s.registerRoutes(router)

	for _, tc := range []struct {
		collection, kind, title string
		oldTMDB, newTMDB        int64
	}{
		{"movies", "movie", "The Glass Harbor", 1002, 1001},
		{"tv", "tv", "Lanterns at Low Tide", 2002, 2001},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			// Use different library IDs from TMDB IDs and from each other. The
			// second row is unlinked and must not be merged into the first.
			var id, other int64
			path := sql.NullString{String: "Previously Matched Folder", Valid: true}
			if tc.kind == "movie" {
				meta, err := mgr.GetMovieMetadata(ctx, tc.oldTMDB)
				require.NoError(t, err)
				id, err = store.CreateMovie(ctx, sqlcdb.Movie{MovieMetadataID: sql.NullInt64{Int64: meta.ID, Valid: true}, Path: path, QualityProfileID: 1}, storage.MovieStateDiscovered)
				require.NoError(t, err)
				other, err = store.CreateMovie(ctx, sqlcdb.Movie{QualityProfileID: 1}, storage.MovieStateDiscovered)
				require.NoError(t, err)
			} else {
				meta, err := mgr.GetSeriesMetadata(ctx, tc.oldTMDB)
				require.NoError(t, err)
				// Offset the series IDs to make mismatched route wiring observable.
				_, err = store.CreateSeries(ctx, sqlcdb.Series{QualityProfileID: 4}, storage.SeriesStateDiscovered)
				require.NoError(t, err)
				id, err = store.CreateSeries(ctx, sqlcdb.Series{SeriesMetadataID: sql.NullInt64{Int64: meta.ID, Valid: true}, Path: path, QualityProfileID: 4}, storage.SeriesStateDiscovered)
				require.NoError(t, err)
				other, err = store.CreateSeries(ctx, sqlcdb.Series{QualityProfileID: 4}, storage.SeriesStateDiscovered)
				require.NoError(t, err)
			}
			request := func(method, path, body string, status int) *httptest.ResponseRecorder {
				t.Helper()
				w := httptest.NewRecorder()
				router.ServeHTTP(w, httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body)))
				require.Equal(t, status, w.Code, w.Body.String())
				return w
			}
			matchPath := func(id any) string { return fmt.Sprintf("/library/%s/%v/metadata-match", tc.collection, id) }
			body := fmt.Sprintf(`{"tmdbID":%d}`, tc.newTMDB)
			for _, invalid := range []string{`{`, `{}`, `{"tmdbID":0}`, `{"tmdbID":-1}`, `{"tmdbID":2147483648}`, `{"tmdbID":"1001"}`, `{"tmdbID":null}`} {
				request(http.MethodPatch, matchPath(id), invalid, http.StatusBadRequest)
			}
			for _, invalidID := range []string{"0", "-1", "nope", "9223372036854775808"} {
				request(http.MethodPatch, matchPath(invalidID), body, http.StatusBadRequest)
			}
			request(http.MethodPost, matchPath(id), body, http.StatusNotFound)
			missing := request(http.MethodPatch, matchPath(99999), body, http.StatusNotFound)
			require.JSONEq(t, `{"response":null,"error":"library item not found"}`, missing.Body.String())
			missingMatch := request(http.MethodPatch, matchPath(id), `{"tmdbID":2147483647}`, http.StatusNotFound)
			require.JSONEq(t, `{"response":null,"error":"selected title was not found on TMDB"}`, missingMatch.Body.String())
			unavailable := request(http.MethodPatch, matchPath(id), `{"tmdbID":555}`, http.StatusBadGateway)
			require.JSONEq(t, `{"response":null,"error":"could not load the selected TMDB match"}`, unavailable.Body.String())
			detailPath := func(id int64) string { return fmt.Sprintf("/%s/%d", tc.kind, id) }
			detail := func(tmdbID int64) map[string]any {
				t.Helper()
				w := request(http.MethodGet, detailPath(tmdbID), "", http.StatusOK)
				var out struct{ Response map[string]any }
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &out))
				return out.Response
			}
			require.Equal(t, float64(id), detail(tc.oldTMDB)["id"], "failed requests do not change the current match")
			for range 2 {
				updated := request(http.MethodPatch, matchPath(id), body, http.StatusOK)
				require.JSONEq(t, fmt.Sprintf(`{"response":{"id":%d,"tmdbID":%d}}`, id, tc.newTMDB), updated.Body.String())
			}
			d := detail(tc.newTMDB)
			require.Equal(t, float64(id), d["id"])
			require.Equal(t, tc.title, d["title"])
			require.Equal(t, path.String, d["path"])
			require.NotEqual(t, float64(id), detail(tc.oldTMDB)["id"], "old details are no longer managed by this row")
			conflict := request(http.MethodPatch, matchPath(other), body, http.StatusConflict)
			require.JSONEq(t, `{"response":null,"error":"TMDB match is already in the library"}`, conflict.Body.String())
			require.Equal(t, float64(id), detail(tc.newTMDB)["id"])
		})
	}
}

func TestCorrectMetadataMatchHTTPStorageFailure(t *testing.T) {
	s := newTestServer()
	r := mux.SetURLVars(httptest.NewRequest(http.MethodPatch, "/match", strings.NewReader(`{"tmdbID":123}`)), map[string]string{"id": "4500000000"})
	w := httptest.NewRecorder()
	s.correctMetadataMatch(func(ctx context.Context, id, tmdbID int64) error {
		require.Equal(t, r.Context(), ctx)
		require.Equal(t, int64(4500000000), id)
		require.Equal(t, int64(123), tmdbID)
		return errors.New("could not update library")
	})(w, r)
	require.Equal(t, http.StatusInternalServerError, w.Code)
	require.JSONEq(t, `{"response":null,"error":"could not update the library match"}`, w.Body.String())
}

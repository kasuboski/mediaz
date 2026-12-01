-- name: ReplaceMovieMetadata :execrows
UPDATE movie SET movie_metadata_id = sqlc.arg(metadata_id) WHERE id = sqlc.arg(movie_id);

-- name: ReplaceSeriesMetadata :execrows
UPDATE series SET series_metadata_id = sqlc.arg(metadata_id) WHERE id = sqlc.arg(series_id);

-- name: SeriesRemapWouldStrandDownload :one
SELECT CAST(EXISTS (
    SELECT 1 FROM season s
    JOIN episode e ON e.season_id = s.id
    JOIN episode_transition et ON et.episode_id = e.id AND et.most_recent = 1
    LEFT JOIN season_metadata sm ON sm.series_metadata_id = sqlc.arg(metadata_id) AND sm.number = s.season_number
        AND sm.tmdb_id IN (SELECT value FROM json_each(CAST(sqlc.arg('season_tmdb_ids') AS TEXT)))
    LEFT JOIN episode_metadata em ON em.season_metadata_id = sm.id AND em.number = e.episode_number
        AND em.tmdb_id IN (SELECT value FROM json_each(CAST(sqlc.arg('episode_tmdb_ids') AS TEXT)))
    WHERE s.series_id = sqlc.arg(series_id)
      AND et.to_state = 'downloading' AND et.download_id <> '' AND et.download_client_id IS NOT NULL
      AND ((s.season_metadata_id IS NOT NULL AND sm.id IS NULL)
        OR (e.episode_metadata_id IS NOT NULL AND em.id IS NULL))
) AS BOOLEAN);

-- name: RemapSeasonMetadata :exec
UPDATE season
SET season_metadata_id = (
    SELECT sm.id FROM season_metadata sm
    WHERE sm.series_metadata_id = sqlc.arg(metadata_id) AND sm.number = season.season_number
        AND sm.tmdb_id IN (SELECT value FROM json_each(CAST(sqlc.arg('season_tmdb_ids') AS TEXT)))
)
WHERE series_id = sqlc.arg(series_id);

-- name: RemapEpisodeMetadata :exec
UPDATE episode
SET episode_metadata_id = (
    SELECT em.id FROM episode_metadata em JOIN season s ON s.season_metadata_id = em.season_metadata_id
    WHERE s.id = episode.season_id AND em.number = episode.episode_number
        AND em.tmdb_id IN (SELECT value FROM json_each(CAST(sqlc.arg('episode_tmdb_ids') AS TEXT)))
)
WHERE season_id IN (SELECT s.id FROM season s WHERE s.series_id = sqlc.arg(series_id));

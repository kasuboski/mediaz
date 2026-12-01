-- name: ReplaceMovieMetadata :execrows
UPDATE movie SET movie_metadata_id = sqlc.arg(metadata_id) WHERE id = sqlc.arg(movie_id);

-- name: ReplaceSeriesMetadata :execrows
UPDATE series SET series_metadata_id = sqlc.arg(metadata_id) WHERE id = sqlc.arg(series_id);

-- name: RemapSeasonMetadata :exec
UPDATE season
SET season_metadata_id = (
    SELECT sm.id FROM season_metadata sm
    WHERE sm.series_metadata_id = sqlc.arg(metadata_id) AND sm.number = season.season_number
)
WHERE series_id = sqlc.arg(series_id);

-- name: RemapEpisodeMetadata :exec
UPDATE episode
SET episode_metadata_id = (
    SELECT em.id FROM episode_metadata em JOIN season s ON s.season_metadata_id = em.season_metadata_id
    WHERE s.id = episode.season_id AND em.number = episode.episode_number
)
WHERE season_id IN (SELECT s.id FROM season s WHERE s.series_id = sqlc.arg(series_id));

/**
 * API client for the Mediaz media management platform
 */

const API_BASE_URL =
  import.meta.env.VITE_API_HOST
    ? `${import.meta.env.VITE_API_HOST}/api/v1`
    : "/api/v1";

/**
 * Generic API response wrapper
 */
interface ApiResponse<T> {
  response: T;
}

/**
 * LibraryMovie interface matching the API schema
 */
export interface LibraryMovie {
  path: string;
  tmdbID: number;
  title: string;
  poster_path: string;
  year?: number;
  state: string;
}

/**
 * LibraryShow interface matching the API schema
 */
export interface LibraryShow {
  path: string;
  tmdbID: number;
  title: string;
  poster_path: string;
  year?: number;
  state: string;
}

/**
 * MediaItem interface that matches what the MediaGrid component expects
 */
export interface MediaItem {
  id: number;
  title: string;
  poster_path: string;
  release_date?: string;
  first_air_date?: string;
  year?: number;
  media_type: "movie" | "tv";
  state?: string;
}

/**
 * MovieDetailResult interface matching the API schema
 */
export interface MovieDetailResult {
  id?: number;
  tmdbID: number;
  imdbID?: string;
  title: string;
  originalTitle?: string;
  overview?: string;
  posterPath: string;
  backdropPath?: string;
  releaseDate?: string;
  year?: number;
  runtime?: number;
  adult?: boolean;
  voteAverage?: number;
  voteCount?: number;
  popularity?: number;
  genres?: string;
  studio?: string;
  website?: string;
  collectionTmdbID?: number;
  collectionTitle?: string;
  libraryStatus: string;
  path?: string;
  qualityProfileID?: number;
  monitored?: boolean;
}

/**
 * Transformed movie detail data for the MovieDetail component
 */
export interface MovieDetail {
  id?: number;
  tmdbID: number;
  imdbID?: string;
  title: string;
  originalTitle?: string;
  overview?: string;
  posterPath: string;
  backdropPath?: string;
  releaseDate?: string;
  year?: number;
  runtime?: number;
  adult?: boolean;
  voteAverage?: number;
  voteCount?: number;
  popularity?: number;
  genres: string[];
  studio?: string;
  website?: string;
  collectionTmdbID?: number;
  collectionTitle?: string;
  libraryStatus: boolean;
  path?: string;
  qualityProfileID?: number;
  monitored: boolean;
}

export interface NetworkInfo {
  name: string;
  logoPath?: string;
}

export interface WatchProvider {
  providerId: number;
  name: string;
  logoPath?: string;
}

export interface ExternalIDs {
  imdbId?: string;
  tvdbId?: number;
}

export interface TVDetailResult {
  id?: number;
  tmdbID: number;
  title: string;
  originalTitle?: string;
  overview?: string;
  posterPath: string;
  backdropPath?: string;
  firstAirDate?: string;
  lastAirDate?: string;
  status?: string;
  nextAirDate?: string;
  originalLanguage?: string;
  productionCountries?: string[];
  networks?: NetworkInfo[];
  seasonCount: number;
  episodeCount: number;
  adult?: boolean;
  voteAverage?: number;
  voteCount?: number;
  popularity?: number;
  genres?: string[];
  libraryStatus: string;
  path?: string;
  qualityProfileID?: number;
  monitored?: boolean;
  monitorNewSeasons?: boolean;
  seasons?: SeasonResult[];
  externalIds?: ExternalIDs;
  watchProviders?: WatchProvider[];
}

export interface TVDetail {
  id?: number;
  tmdbID: number;
  title: string;
  originalTitle?: string;
  overview?: string;
  posterPath: string;
  backdropPath?: string;
  firstAirDate?: string;
  lastAirDate?: string;
  status?: string;
  nextAirDate?: string;
  originalLanguage?: string;
  productionCountries: string[];
  networks: NetworkInfo[];
  seasonCount: number;
  episodeCount: number;
  adult?: boolean;
  voteAverage?: number;
  voteCount?: number;
  popularity?: number;
  genres: string[];
  libraryStatus: boolean;
  path?: string;
  qualityProfileID?: number;
  monitored: boolean;
  monitorNewSeasons?: boolean;
  seasons: SeasonResult[];
  externalIds?: ExternalIDs;
  watchProviders: WatchProvider[];
}

/**
 * Quality profile request/response types
 */
export interface QualityDefinition {
  ID: number;
  Name: string;
  MediaType: string;
  PreferredSize: number;
  MinSize: number;
  MaxSize: number;
}

export interface ProfileQuality {
  id: number;
  name: string;
  type: string;
  preferredSize: number;
  minSize: number;
  maxSize: number;
}

export interface QualityProfile {
  id: number;
  name: string;
  cutoff_quality_id: number | null;
  upgradeAllowed: boolean;
  qualities: ProfileQuality[];
}

export interface CreateQualityProfileRequest {
  name: string;
  cutoffQualityId: number | null;
  upgradeAllowed: boolean;
  qualityIds: number[];
}

export interface UpdateQualityProfileRequest {
  name: string;
  cutoffQualityId: number | null;
  upgradeAllowed: boolean;
  qualityIds: number[];
}

export interface CreateQualityDefinitionRequest {
  name: string;
  type: 'movie' | 'episode';
  preferredSize: number;
  minSize: number;
  maxSize: number;
}

export interface UpdateQualityDefinitionRequest {
  name: string;
  type: 'movie' | 'episode';
  preferredSize: number;
  minSize: number;
  maxSize: number;
}

export interface PendingQualityDefinition {
  tempId: string;
  name: string;
  type: 'movie' | 'episode';
  preferredSize: number;
  minSize: number;
  maxSize: number;
}

/**
 * Request types for adding media to library
 */
export interface AddMovieRequest {
  tmdbID: number;
  qualityProfileID: number;
}

export interface AddSeriesRequest {
  tmdbID: number;
  qualityProfileID: number;
  monitored?: boolean;
  monitorNewSeasons?: boolean;
  selection?: { mode: 'all' | 'none' | 'custom'; seasons?: { seasonNumber: number; monitored: boolean; qualityProfileID?: number | null; episodes: { episodeNumber: number; monitored: boolean; qualityProfileID?: number | null }[] }[] };
}

export interface TVSelectionPatch {
  monitored?: boolean;
  monitorNewSeasons?: boolean;
  qualityProfileID?: number;
  seasons?: { id: number; monitored?: boolean; qualityProfileID?: number | null }[];
  episodes?: { id: number; monitored?: boolean; qualityProfileID?: number | null }[];
}

/**
 * Response types for added media
 */
export interface AddMovieResponse {
  path: string;
  tmdbID: number;
  title: string;
  poster_path: string;
  year?: number;
  state: string;
  qualityProfileID?: number;
}

export interface AddSeriesResponse {
  path: string;
  tmdbID: number;
  title: string;
  poster_path: string;
  year?: number;
  state: string;
  qualityProfileID?: number;
}

/**
 * Generic API error class
 */
export class ApiError extends Error {
  constructor(public status: number, message: string) {
    super(message);
    this.name = 'ApiError';
  }
}

/**
 * Generic fetch wrapper with error handling
 */
async function apiRequest<T>(
  endpoint: string,
  options?: RequestInit,
  readErrorMessage = false,
): Promise<T> {
  const url = `${API_BASE_URL}${endpoint}`;
  try {
    const response = await fetch(url, {
      headers: { 'Content-Type': 'application/json' },
      ...options,
    });
    if (!response.ok) {
      let message = `HTTP ${response.status}: ${response.statusText}`;
      if (readErrorMessage && response.headers.get('content-type')?.includes('application/json')) {
        const body = await response.json().catch(() => null);
        if (typeof body?.error === 'string' && body.error) message = body.error;
      }
      throw new ApiError(response.status, message);
    }
    if (response.status === 202 || response.status === 204 || response.headers?.get?.('content-length') === '0') {
      return undefined as T;
    }
    if (typeof response.text !== 'function') {
      const data: ApiResponse<T> = await response.json();
      return data.response;
    }
    const text = await response.text();
    if (!text.trim()) return undefined as T;
    const data: ApiResponse<T> = JSON.parse(text);
    return data.response;
  } catch (error) {
    if (error instanceof ApiError) {
      throw error;
    }
    throw new ApiError(0, error instanceof Error ? error.message : 'Unknown error occurred');
  }
}

function transformLibraryMovieToMediaItem(movie: LibraryMovie): MediaItem {
  return {
    id: movie.tmdbID,
    title: movie.title,
    poster_path: movie.poster_path,
    release_date: movie.year ? `${movie.year}-01-01` : undefined,
    year: movie.year,
    media_type: "movie" as const,
    state: movie.state,
  };
}

function transformLibraryShowToMediaItem(show: LibraryShow): MediaItem {
  return {
    id: show.tmdbID,
    title: show.title,
    poster_path: show.poster_path,
    first_air_date: show.year ? `${show.year}-01-01` : undefined,
    year: show.year,
    media_type: "tv" as const,
    state: show.state,
  };
}

function transformMovieDetailResult(result: MovieDetailResult): MovieDetail {
  return {
    ...result,
    genres: result.genres ? result.genres.split(',').map(g => g.trim()) : [],
    libraryStatus: result.libraryStatus !== 'Not In Library',
    monitored: result.monitored ?? false,
  };
}

function transformTVDetailResult(result: TVDetailResult): TVDetail {
  return {
    ...result,
    genres: result.genres ?? [],
    productionCountries: result.productionCountries ?? [],
    networks: result.networks ?? [],
    libraryStatus: result.libraryStatus !== 'Not In Library',
    monitored: result.monitored ?? false,
    seasons: result.seasons ?? [],
    watchProviders: result.watchProviders ?? [],
  };
}

export interface LibraryPaginationParams {
  page: number;
  pageSize: number;
  states?: readonly string[];
}

export interface LibraryPage<T> {
  items: T[];
  pagination: PaginationMeta;
  byState: Record<string, number>;
}

export interface LibraryMediaPage extends Omit<LibraryPage<MediaItem>, 'items'> {
  items: MediaItem[];
}

function libraryParams(params: LibraryPaginationParams): string {
  const query = new URLSearchParams({ page: String(params.page), pageSize: String(params.pageSize) });
  [...new Set(params.states ?? [])].sort().forEach(state => query.append('state', state));
  return `?${query.toString()}`;
}

export const metadataMatchApi = {
  correct(mediaType: 'movie' | 'tv', libraryID: number, tmdbID: number) {
    const collection = mediaType === 'movie' ? 'movies' : 'tv';
    return apiRequest<{ id: number; tmdbID: number }>(`/library/${collection}/${libraryID}/metadata-match`, {
      method: 'PATCH',
      body: JSON.stringify({ tmdbID }),
    }, true);
  },
};

export const moviesApi = {
  async getLibraryMovies(params: LibraryPaginationParams): Promise<LibraryMediaPage> {
    const result = await apiRequest<LibraryPage<LibraryMovie>>(`/library/movies${libraryParams(params)}`);
    return { ...result, items: result.items.map(transformLibraryMovieToMediaItem) };
  },
  async getMovieDetail(tmdbID: number): Promise<MovieDetail> {
    const result = await apiRequest<MovieDetailResult>(`/movie/${tmdbID}`);
    return transformMovieDetailResult(result);
  },
  async addMovie(request: AddMovieRequest): Promise<AddMovieResponse> {
    return apiRequest<AddMovieResponse>('/library/movies', {
      method: 'POST',
      body: JSON.stringify(request),
    });
  },
  async deleteMovie(movieID: number, deleteFiles: boolean = false): Promise<void> {
    const endpoint = `/library/movies/${movieID}${deleteFiles ? '?deleteFiles=true' : ''}`;
    return apiRequest<void>(endpoint, { method: 'DELETE' });
  },
  async updateMovieMonitored(movieID: number, monitored: boolean): Promise<MovieDetail> {
    const result = await apiRequest<MovieDetailResult>(`/library/movies/${movieID}/monitored`, {
      method: 'PATCH',
      body: JSON.stringify({ monitored }),
    });
    return transformMovieDetailResult(result);
  },
};

/**
 * SeasonResult interface matching the backend SeasonResult struct
 */
export interface SeasonResult {
  tmdbID: number;
  seriesID: number;
  seasonNumber: number;
  title: string;
  overview?: string;
  airDate?: string;
  posterPath?: string;
  episodeCount: number;
  monitored: boolean;
  id?: number | null;
  qualityProfileID?: number | null;
  effectiveQualityProfileID?: number | null;
  qualityProfileSource?: 'season' | 'series' | null;
  episodes?: EpisodeResult[];
}

/**
 * EpisodeResult interface matching the backend EpisodeResult struct
 */
export interface EpisodeResult {
  tmdbID: number;
  seriesID: number;
  seasonNumber: number;
  episodeNumber: number;
  title: string;
  overview?: string;
  airDate?: string;
  stillPath?: string;
  runtime?: number;
  voteAverage?: number;
  monitored: boolean;
  downloaded: boolean;
  id?: number | null;
  state?: string | null;
  qualityProfileID?: number | null;
  effectiveQualityProfileID?: number | null;
  qualityProfileSource?: 'episode' | 'season' | 'series' | null;
}

export const tvApi = {
  async getLibraryShows(params: LibraryPaginationParams): Promise<LibraryMediaPage> {
    const result = await apiRequest<LibraryPage<LibraryShow>>(`/library/tv${libraryParams(params)}`);
    return { ...result, items: result.items.map(transformLibraryShowToMediaItem) };
  },
  async getTVDetail(tmdbID: number): Promise<TVDetail> {
    const result = await apiRequest<TVDetailResult>(`/tv/${tmdbID}`);
    return transformTVDetailResult(result);
  },
  async addSeries(request: AddSeriesRequest): Promise<AddSeriesResponse> {
    return apiRequest<AddSeriesResponse>('/library/tv', {
      method: 'POST',
      body: JSON.stringify(request),
    });
  },
  async deleteSeries(seriesID: number, deleteDirectory: boolean = false): Promise<void> {
    const endpoint = `/library/tv/${seriesID}${deleteDirectory ? '?deleteDirectory=true' : ''}`;
    return apiRequest<void>(endpoint, { method: 'DELETE' });
  },
  async updateSelection(seriesID: number, patch: TVSelectionPatch): Promise<TVDetail> {
    const result = await apiRequest<TVDetailResult>(`/library/tv/${seriesID}/selection`, { method: 'PATCH', body: JSON.stringify(patch) });
    return transformTVDetailResult(result);
  },
  async requestSeries(seriesID: number): Promise<void> { return apiRequest<void>(`/library/tv/${seriesID}/search`, { method: 'POST' }); },
  async requestSeason(id: number): Promise<void> { return apiRequest<void>(`/season/${id}/search`, { method: 'POST' }); },
  async requestEpisode(id: number): Promise<void> { return apiRequest<void>(`/episode/${id}/search`, { method: 'POST' }); },
  async updateSeriesMonitored(seriesID: number, monitored: boolean): Promise<TVDetail> {
    const result = await apiRequest<TVDetailResult>(`/library/tv/${seriesID}/monitored`, {
      method: 'PATCH',
      body: JSON.stringify({ monitored }),
    });
    return transformTVDetailResult(result);
  },
};

// Library Configuration & Stats Types
export interface LibraryConfig {
  movieDir: string;
  tvDir: string;
  downloadMountDir: string;
}

export interface ServerConfig {
  port: number;
}

export interface JobsConfig {
  movieReconcile: string;
  movieIndex: string;
  seriesReconcile: string;
  seriesIndex: string;
}

export interface ConfigSummary {
  library: LibraryConfig;
  server: ServerConfig;
  jobs: JobsConfig;
}

export interface MovieStats {
  total: number;
  byState: Record<string, number>;
}

export interface TVStats {
  total: number;
  byState: Record<string, number>;
}

export interface LibraryStats {
  movies: MovieStats;
  tv: TVStats;
}

// Library API
export const libraryApi = {
  async getConfig(): Promise<ConfigSummary> {
    return await apiRequest<ConfigSummary>('/config');
  },
  async getLibraryStats(): Promise<LibraryStats> {
    return await apiRequest<LibraryStats>('/library/stats');
  },
};

/**
 * SearchMediaResult interface matching the backend SearchMediaResult struct
 * TV shows use "name" and "first_air_date" while movies use "title" and "release_date"
 */
export interface SearchMediaResult {
  adult?: boolean;
  backdrop_path?: string;
  genre_ids?: number[];
  id?: number;
  original_language?: string;
  original_title?: string;
  original_name?: string; // TV shows use original_name
  overview?: string;
  popularity?: number;
  poster_path?: string;
  release_date?: string; // Movies use release_date
  first_air_date?: string; // TV shows use first_air_date
  title?: string; // Movies use title
  name?: string; // TV shows use name
  video?: boolean;
  vote_average?: number;
  vote_count?: number;
}

/**
 * SearchMediaResponse interface matching the backend SearchMediaResponse struct
 */
export interface SearchMediaResponse {
  page?: number;
  total_pages?: number;
  total_results?: number;
  results?: SearchMediaResult[];
}

function transformSearchResultToMediaItem(
  result: SearchMediaResult,
  mediaType: "movie" | "tv"
): MediaItem | null {
  // Early return if no valid ID
  if (!result.id) {
    return null;
  }

  // TV shows use "name" and "first_air_date", movies use "title" and "release_date"
  // Fallback: if name/title is missing, try to use overview or generic label
  const title = mediaType === "tv"
    ? (result.name || result.title || result.overview?.substring(0, 50) || "TV Show")
    : (result.title || result.overview?.substring(0, 50) || "Movie");
  const date = mediaType === "tv" ? result.first_air_date : result.release_date;

  return {
    id: result.id,
    title: title,
    poster_path: result.poster_path || "",
    release_date: mediaType === "movie" ? date : undefined,
    first_air_date: mediaType === "tv" ? date : undefined,
    media_type: mediaType,
  };
}

// Search API
export interface MediaSearchPage {
  items: MediaItem[];
  pagination: PaginationMeta;
}

function transformSearchPage(response: SearchMediaResponse, mediaType: 'movie' | 'tv'): MediaSearchPage {
  return {
    items: (response.results ?? []).map(result => transformSearchResultToMediaItem(result, mediaType)).filter((item): item is MediaItem => item !== null),
    pagination: { page: response.page ?? 1, pageSize: 20, totalItems: response.total_results ?? 0, totalPages: response.total_pages ?? 0 },
  };
}

export const searchApi = {
  async searchMoviesPage(query: string, page: number): Promise<MediaSearchPage> {
    const params = new URLSearchParams({ query: query.trim(), page: String(page) });
    return transformSearchPage(await apiRequest<SearchMediaResponse>(`/discover/movie?${params}`), 'movie');
  },
  async searchTVPage(query: string, page: number): Promise<MediaSearchPage> {
    const params = new URLSearchParams({ query: query.trim(), page: String(page) });
    return transformSearchPage(await apiRequest<SearchMediaResponse>(`/discover/tv?${params}`), 'tv');
  },
};

/**
 * Job types matching the backend JobType
 */
export type JobType = 'MovieIndex' | 'MovieReconcile' | 'MovieMetadata' | 'SeriesIndex' | 'SeriesReconcile' | 'SeriesMetadata';

/**
 * Job states matching the backend JobState
 */
export type JobState = '' | 'pending' | 'running' | 'error' | 'done' | 'cancelled';

/**
 * Job interface matching the backend JobResponse
 */
export interface Job {
  id: number;
  type: JobType;
  state: JobState;
  createdAt: string;
  updatedAt: string;
  error?: string;
}

/**
 * JobListResponse interface matching the backend
 */
export interface PaginationParams {
  page?: number;
  pageSize?: number;
}

export interface PaginationMeta {
  page: number;
  pageSize: number;
  totalItems: number;
  totalPages: number;
}

export interface PagedResponse<T> { items: T[]; pagination: PaginationMeta }

async function fetchAllPages<T>(fetchPage: (params: PaginationParams) => Promise<PagedResponse<T>>): Promise<T[]> {
  const all: T[] = [];
  let page = 1;
  while (true) {
    const result = await fetchPage({ page, pageSize: 100 });
    all.push(...result.items);
    if (page >= result.pagination.totalPages) return all;
    page++;
  }
}

function positive(value: number | undefined, fallback: number): number {
  return Number.isFinite(value) && value! > 0 ? Math.floor(value!) : fallback;
}

function pageParams(params: PaginationParams = {}): string {
  const query = new URLSearchParams({ page: String(params.page ?? 1), pageSize: String(params.pageSize ?? 50) });
  return `?${query}`;
}

export interface JobListResponse {
  jobs: Job[];
  count: number;
  pagination?: PaginationMeta;
}

/**
 * Jobs API for managing background jobs
 */
export const jobsApi = {
  async listJobs(params?: PaginationParams): Promise<JobListResponse> {
    const queryParams = new URLSearchParams();

    if (params?.page !== undefined && params.page > 0) {
      queryParams.set('page', params.page.toString());
    }

    if (params?.pageSize !== undefined && params.pageSize >= 0) {
      queryParams.set('pageSize', params.pageSize.toString());
    }

    const endpoint = queryParams.toString()
      ? `/jobs?${queryParams.toString()}`
      : '/jobs';

    return apiRequest<JobListResponse>(endpoint);
  },

  async getJob(id: number): Promise<Job> {
    return apiRequest<Job>(`/jobs/${id}`);
  },

  async triggerJob(type: JobType): Promise<Job> {
    return apiRequest<Job>('/jobs', {
      method: 'POST',
      body: JSON.stringify({ type }),
    });
  },

  async cancelJob(id: number): Promise<Job> {
    return apiRequest<Job>(`/jobs/${id}/cancel`, {
      method: 'POST',
    });
  },
};

export interface DownloadClient {
  ID: number;
  Type: string;
  Implementation: string;
  Scheme: string;
  Host: string;
  Port: number;
  APIKey?: string | null;
}

export interface CreateDownloadClientRequest {
  type: string;
  implementation: string;
  scheme: string;
  host: string;
  port: number;
  apiKey?: string | null;
}

export interface UpdateDownloadClientRequest extends CreateDownloadClientRequest {
  id: number;
}

export const downloadClientsApi = {
  async getDownloadClientsPage(params: PaginationParams = {}): Promise<PagedResponse<DownloadClient>> { return apiRequest<PagedResponse<DownloadClient>>(`/download/clients${pageParams(params)}`); },
  async listClients(): Promise<DownloadClient[]> { return fetchAllPages(params => downloadClientsApi.getDownloadClientsPage(params)); },

  async getClient(id: number): Promise<DownloadClient> {
    return apiRequest<DownloadClient>(`/download/clients/${id}`);
  },

  async createClient(request: CreateDownloadClientRequest): Promise<DownloadClient> {
    return apiRequest<DownloadClient>('/download/clients', {
      method: 'POST',
      body: JSON.stringify(request),
    });
  },

  async updateClient(id: number, request: UpdateDownloadClientRequest): Promise<DownloadClient> {
    return apiRequest<DownloadClient>(`/download/clients/${id}`, {
      method: 'PUT',
      body: JSON.stringify(request),
    });
  },

  async deleteClient(id: number): Promise<void> {
    return apiRequest<void>(`/download/clients/${id}`, {
      method: 'DELETE',
    });
  },

  async testConnection(request: CreateDownloadClientRequest): Promise<void> {
    return apiRequest<void>('/download/clients/test', {
      method: 'POST',
      body: JSON.stringify(request),
    });
  },
};

export interface Indexer {
  id: number;
  name: string;
  source: string;
  priority: number;
  uri: string;
}

export interface IndexerRequest {
  name: string;
  priority: number;
  uri: string;
  api_key?: string;
}

export const indexersApi = {
  async getIndexersPage(params: PaginationParams = {}): Promise<PagedResponse<Indexer>> { return apiRequest<PagedResponse<Indexer>>(`/indexers${pageParams(params)}`); },
  async list(): Promise<Indexer[]> { return fetchAllPages(params => indexersApi.getIndexersPage(params)); },

  async create(request: IndexerRequest): Promise<Indexer> {
    return apiRequest<Indexer>('/indexers', {
      method: 'POST',
      body: JSON.stringify(request),
    });
  },

  async update(id: number, request: IndexerRequest): Promise<Indexer> {
    return apiRequest<Indexer>(`/indexers/${id}`, {
      method: 'PUT',
      body: JSON.stringify(request),
    });
  },

  async delete(id: number): Promise<void> {
    return apiRequest<void>(`/indexers/${id}`, {
      method: 'DELETE',
    });
  },
};

export interface IndexerSource {
  id: number;
  name: string;
  implementation: string;
  scheme: string;
  host: string;
  apiPath: string;
  port?: number;
  enabled: boolean;
}

export interface AddIndexerSourceRequest {
  name: string;
  implementation: string;
  scheme: string;
  host: string;
  apiPath?: string;
  port?: number;
  apiKey?: string;
  enabled: boolean;
}

export interface UpdateIndexerSourceRequest {
  name: string;
  implementation: string;
  scheme: string;
  host: string;
  apiPath?: string;
  port?: number;
  apiKey?: string;
  enabled: boolean;
}

export const indexerSourcesApi = {
  async getIndexerSourcesPage(params: PaginationParams = {}): Promise<PagedResponse<IndexerSource>> { return apiRequest<PagedResponse<IndexerSource>>(`/indexer-sources${pageParams(params)}`); },
  async list(): Promise<IndexerSource[]> { return fetchAllPages(params => indexerSourcesApi.getIndexerSourcesPage(params)); },

  async create(request: AddIndexerSourceRequest): Promise<IndexerSource> {
    return apiRequest<IndexerSource>('/indexer-sources', {
      method: 'POST',
      body: JSON.stringify(request),
    });
  },

  async get(id: number): Promise<IndexerSource> {
    return apiRequest<IndexerSource>(`/indexer-sources/${id}`);
  },

  async update(id: number, request: UpdateIndexerSourceRequest): Promise<IndexerSource> {
    return apiRequest<IndexerSource>(`/indexer-sources/${id}`, {
      method: 'PUT',
      body: JSON.stringify(request),
    });
  },

  async delete(id: number): Promise<void> {
    return apiRequest<void>(`/indexer-sources/${id}`, {
      method: 'DELETE',
    });
  },

  async test(request: AddIndexerSourceRequest): Promise<void> {
    return apiRequest<void>('/indexer-sources/test', {
      method: 'POST',
      body: JSON.stringify(request),
    });
  },

  async refresh(id: number): Promise<void> {
    return apiRequest<void>(`/indexer-sources/${id}/refresh`, {
      method: 'POST',
    });
  },
};

/**
 * Quality Profiles API
 */
export const qualityProfilesApi = {
  async getQualityProfilesPage(params: PaginationParams = {}, mediaType?: 'movie' | 'series'): Promise<PagedResponse<QualityProfile>> {
    const query = new URLSearchParams({ page: String(params.page ?? 1), pageSize: String(params.pageSize ?? 50) });
    if (mediaType) query.set('type', mediaType);
    return apiRequest<PagedResponse<QualityProfile>>(`/quality/profiles?${query}`);
  },
  async listProfiles(mediaType?: 'movie' | 'series'): Promise<QualityProfile[]> { return fetchAllPages(params => qualityProfilesApi.getQualityProfilesPage(params, mediaType)); },

  async getProfile(id: number): Promise<QualityProfile> {
    return apiRequest<QualityProfile>(`/quality/profiles/${id}`);
  },

  async createProfile(request: CreateQualityProfileRequest): Promise<QualityProfile> {
    return apiRequest<QualityProfile>('/quality/profiles', {
      method: 'POST',
      body: JSON.stringify(request),
    });
  },

  async updateProfile(id: number, request: UpdateQualityProfileRequest): Promise<QualityProfile> {
    return apiRequest<QualityProfile>(`/quality/profiles/${id}`, {
      method: 'PUT',
      body: JSON.stringify(request),
    });
  },

  async deleteProfile(id: number): Promise<void> {
    return apiRequest<void>(`/quality/profiles/${id}`, {
      method: 'DELETE',
    });
  },
};

/**
 * Quality Definitions API
 */
export const qualityDefinitionsApi = {
  async getQualityDefinitionsPage(params: PaginationParams = {}, type?: 'movie' | 'series'): Promise<PagedResponse<QualityDefinition>> {
    const query = new URLSearchParams({ page: String(params.page ?? 1), pageSize: String(params.pageSize ?? 50) });
    if (type) query.set('type', type);
    return apiRequest<PagedResponse<QualityDefinition>>(`/quality/definitions?${query}`);
  },
  async listDefinitions(): Promise<QualityDefinition[]> { return fetchAllPages(params => qualityDefinitionsApi.getQualityDefinitionsPage(params)); },

  async getDefinition(id: number): Promise<QualityDefinition> {
    return apiRequest<QualityDefinition>(`/quality/definitions/${id}`);
  },

  async createDefinition(request: CreateQualityDefinitionRequest): Promise<QualityDefinition> {
    return apiRequest<QualityDefinition>('/quality/definitions', {
      method: 'POST',
      body: JSON.stringify(request),
    });
  },

  async updateDefinition(id: number, request: UpdateQualityDefinitionRequest): Promise<QualityDefinition> {
    return apiRequest<QualityDefinition>(`/quality/definitions/${id}`, {
      method: 'PUT',
      body: JSON.stringify(request),
    });
  },

  async deleteDefinition(id: number): Promise<void> {
    return apiRequest<void>(`/quality/definitions/${id}`, {
      method: 'DELETE',
    });
  },
};

export const metadataApi = {
  async refreshMoviesMetadata(tmdbIds?: number[]): Promise<string> {
    return apiRequest<string>('/movies/refresh', {
      method: 'POST',
      body: JSON.stringify({ tmdbIds: tmdbIds || [] }),
    });
  },
  async refreshSeriesMetadata(tmdbIds?: number[]): Promise<string> {
    return apiRequest<string>('/tv/refresh', {
      method: 'POST',
      body: JSON.stringify({ tmdbIds: tmdbIds || [] }),
    });
  },
};

/**
 * Activity API types
 */
export interface DownloadClientInfo {
  id: number;
  host: string;
  port: number;
}

export interface EpisodeInfo {
  seasonNumber: number;
  episodeNumber: number;
}

export interface ActiveMovie {
  id: number;
  tmdbID: number;
  title: string;
  year: number;
  poster_path: string;
  state: string;
  stateSince: string;
  duration: string;
  downloadClient: DownloadClientInfo;
  downloadID: string;
}

export interface ActiveSeries {
  id: number;
  tmdbID: number;
  title: string;
  year: number;
  poster_path: string;
  state: string;
  stateSince: string;
  duration: string;
  downloadClient: DownloadClientInfo;
  downloadID: string;
  currentEpisode: EpisodeInfo;
}

export interface ActiveJob {
  id: number;
  type: string;
  state: string;
  createdAt: string;
  updatedAt: string;
  duration: string;
}

export interface ActivePaginationParams {
  moviesPage?: number;
  seriesPage?: number;
  jobsPage?: number;
  page?: number;
  pageSize?: number;
}

export interface ActiveActivityResponse {
  movies: ActiveMovie[];
  series: ActiveSeries[];
  jobs: ActiveJob[];
  counts: { movies: number; series: number; jobs: number; total: number };
  pagination: { movies: PaginationMeta; series: PaginationMeta; jobs: PaginationMeta };
}

export interface FailureItem {
  type: string;
  id: number;
  title: string;
  subtitle: string;
  state: string;
  failedAt: string;
  error: string;
  retryable: boolean;
}

export interface FailuresResponse {
  failures: FailureItem[];
  pagination: PaginationMeta;
}

export interface MovieCounts {
  downloaded?: number;
  downloading?: number;
}

export interface SeriesCounts {
  completed?: number;
  downloading?: number;
}

export interface JobCounts {
  done?: number;
  error?: number;
}

export interface TimelineEntry {
  date: string;
  movies: MovieCounts;
  series: SeriesCounts;
  jobs: JobCounts;
}

export interface TransitionItem {
  id: number;
  entityType: string;
  entityId: number;
  entityTitle: string;
  toState: string;
  fromState: string | null;
  createdAt: string;
}

export interface TimelineResponse {
  timeline: TimelineEntry[];
  transitions: TransitionItem[];
  count: number;
}

export interface EntityInfo {
  type: string;
  id: number;
  title: string;
  poster_path: string;
}

export interface TransitionMetadata {
  downloadClient?: DownloadClientInfo;
  downloadID?: string;
}

export interface HistoryEntry {
  sortKey: number;
  toState: string;
  fromState: string | null;
  createdAt: string;
  duration: string;
  metadata: TransitionMetadata | null;
}

export interface HistoryResponse {
  entity: EntityInfo;
  history: HistoryEntry[];
  pagination: PaginationMeta;
}

/**
 * Activity API for monitoring downloads, jobs, and system activity
 */
export const activityApi = {
  async getActiveActivity(params: ActivePaginationParams = {}, signal?: AbortSignal): Promise<ActiveActivityResponse> {
    const fallback = params.page ?? 1;
    const query = new URLSearchParams({
      moviesPage: String(positive(params.moviesPage, fallback)),
      seriesPage: String(positive(params.seriesPage, fallback)),
      jobsPage: String(positive(params.jobsPage, fallback)),
      pageSize: String(positive(params.pageSize, 50)),
    });
    return apiRequest<ActiveActivityResponse>(`/activity/active?${query}`, { signal });
  },

  async getRecentFailures(hours = 24, params: PaginationParams = {}, signal?: AbortSignal): Promise<FailuresResponse> {
    return apiRequest<FailuresResponse>(`/activity/failures?hours=${hours}&${pageParams(params).slice(1)}`, { signal });
  },

  async getActivityTimeline(days: number = 1, page: number = 1, pageSize: number = 20): Promise<TimelineResponse> {
    const params = new URLSearchParams({ days: days.toString() });
    if (page > 1) params.append('page', page.toString());
    if (pageSize > 0) params.append('pageSize', pageSize.toString());
    return apiRequest<TimelineResponse>(`/activity/timeline?${params.toString()}`);
  },

  async getEntityHistory(entityType: string, entityId: number, params: PaginationParams = {}, signal?: AbortSignal): Promise<HistoryResponse> {
    return apiRequest<HistoryResponse>(`/activity/history/${entityType}/${entityId}${pageParams(params)}`, { signal });
  },
};

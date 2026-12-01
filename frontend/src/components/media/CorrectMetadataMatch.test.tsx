import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { MemoryRouter, useLocation } from 'react-router-dom';
import { afterEach, expect, it, vi } from 'vitest';
import { CorrectMetadataMatch } from './CorrectMetadataMatch';
import { queryKeys } from '@/lib/queries';

const json = (payload: unknown, status = 200) => new Response(JSON.stringify(payload), { status, headers: { 'Content-Type': 'application/json' } });
const response = (data: unknown) => json({ response: data });

function Location() {
  const location = useLocation();
  return <output aria-label="Location">{location.pathname} {location.state?.returnTo}</output>;
}

function setup(mediaType: 'movie' | 'tv') {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const keys = mediaType === 'movie' ? queryKeys.movies : queryKeys.tv;
  client.setQueryData(keys.detail(711), { id: 42 });
  client.setQueryData(keys.detail(812), { id: null });
  client.setQueryData(keys.library({ page: 1, pageSize: 50 }), [{ tmdbID: 711 }]);
  let attempts = 0;
  const searchPath = `/api/v1/discover/${mediaType}`;
  const patchPath = `/api/v1/library/${mediaType === 'movie' ? 'movies' : 'tv'}/42/metadata-match`;
  const api = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = new URL(String(input), 'http://localhost');
    if (url.pathname === searchPath) {
      if (url.searchParams.get('query') === 'No such title') return response({ results: [] });
      if (url.searchParams.get('query') === 'Broken search') return json({ error: 'Service down' }, 503);
      const page = Number(url.searchParams.get('page'));
      return response({
        page, total_results: 2, total_pages: 2,
        results: page === 1
          ? [{ id: 711, title: 'Wrong title', name: 'Wrong title', release_date: '1995-07-11' }]
          : [{ id: 812, title: 'Right title', name: 'Right title', first_air_date: '2000-05-04' }],
      });
    }
    if (url.pathname === patchPath && init?.method === 'PATCH') {
      attempts++;
      if (attempts === 1) return json({ error: 'TMDB match is already in the library' }, 409);
      return response({ id: 42, tmdbID: 812 });
    }
    throw new Error(`Unexpected request: ${url.pathname}`);
  });
  vi.stubGlobal('fetch', api);
  const onCorrected = vi.fn();
  render(
    <QueryClientProvider client={client}>
      <MemoryRouter initialEntries={[{ pathname: `/${mediaType}/711`, state: { returnTo: '/library?state=discovered' } }]}>
        <CorrectMetadataMatch mediaType={mediaType} libraryID={42} currentTMDBID={711} title="Wrong title" onCorrected={onCorrected} />
        <Location />
      </MemoryRouter>
    </QueryClientProvider>,
  );
  fireEvent.click(screen.getByRole('button', { name: 'Correct TMDB match' }));
  const dialog = within(screen.getByRole('dialog', { name: 'Correct TMDB match' }));
  const field = dialog.getByRole('textbox', { name: 'Search TMDB by title' });
  const search = () => fireEvent.click(dialog.getByRole('button', { name: 'Search' }));
  return { api, client, keys, onCorrected, searchPath, patchPath, dialog, field, search };
}

afterEach(() => { cleanup(); vi.unstubAllGlobals(); });

it.each(['movie', 'tv'] as const)('searches and applies an explicit %s selection using the library ID', async mediaType => {
  const { api, client, keys, onCorrected, searchPath, patchPath, dialog, field, search } = setup(mediaType);
  expect(field).toHaveValue('Wrong title');
  expect(api).not.toHaveBeenCalled();
  fireEvent.change(field, { target: { value: '  Right title  ' } });
  search();
  expect(await dialog.findByRole('radio', { name: /Current match/ })).toBeDisabled();
  const apply = dialog.getByRole('button', { name: 'Use selected match' });
  expect(apply).toBeDisabled();
  fireEvent.click(dialog.getByRole('button', { name: 'Next' }));
  fireEvent.click(await dialog.findByRole('radio', { name: /Right title/ }));
  expect(apply).toBeEnabled();
  expect(api.mock.calls.every(([url]) => String(url).includes(searchPath))).toBe(true);
  const requestedPages = api.mock.calls.map(([url]) => new URL(String(url), 'http://localhost').search);
  expect(requestedPages).toEqual(['?query=Right+title&page=1', '?query=Right+title&page=2']);

  fireEvent.click(apply);
  expect(await dialog.findByRole('alert')).toHaveTextContent('TMDB match is already in the library');
  expect(screen.getByLabelText('Location')).toHaveTextContent(`/${mediaType}/711`);
  expect(onCorrected).not.toHaveBeenCalled();
  fireEvent.click(apply);
  await waitFor(() => expect(screen.getByLabelText('Location')).toHaveTextContent(`/${mediaType}/812 /library?state=discovered`));
  expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  expect(onCorrected).toHaveBeenCalledTimes(1);
  const patches = api.mock.calls.filter(([url]) => String(url).endsWith(patchPath)).map(([, init]) => JSON.parse(String(init?.body)));
  expect(patches).toEqual([{ tmdbID: 812 }, { tmdbID: 812 }]);
  expect(client.getQueryState(keys.detail(711))?.isInvalidated).toBe(true);
  expect(client.getQueryState(keys.detail(812))?.isInvalidated).toBe(true);
  expect(client.getQueryState(keys.library({ page: 1, pageSize: 50 }))?.isInvalidated).toBe(true);
});

it('makes empty results and failures recoverable, and resets search when canceled', async () => {
  const { api, dialog, field, search } = setup('movie');
  fireEvent.change(field, { target: { value: '  ' } });
  expect(dialog.getByRole('button', { name: 'Search' })).toBeDisabled();
  expect(api).not.toHaveBeenCalled();
  fireEvent.change(field, { target: { value: 'No such title' } });
  search();
  expect(await dialog.findByText(/No matches for/)).toBeInTheDocument();
  fireEvent.change(field, { target: { value: 'Broken search' } });
  search();
  expect(await dialog.findByRole('alert')).toHaveTextContent('Could not search TMDB');
  fireEvent.click(dialog.getByRole('button', { name: 'Cancel' }));
  fireEvent.click(screen.getByRole('button', { name: 'Correct TMDB match' }));
  expect(screen.getByRole('textbox', { name: 'Search TMDB by title' })).toHaveValue('Wrong title');
  expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  expect(api.mock.calls).toHaveLength(2);
});

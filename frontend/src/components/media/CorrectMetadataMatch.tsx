import { useState, type FormEvent } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { useLocation, useNavigate } from 'react-router-dom';
import { toast } from 'sonner';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle, DialogTrigger } from '@/components/ui/dialog';
import { metadataMatchApi } from '@/lib/api';
import { queryKeys, useSearchMoviesPage, useSearchTVPage } from '@/lib/queries';

interface Props {
  mediaType: 'movie' | 'tv';
  libraryID: number;
  currentTMDBID: number;
  title: string;
  onCorrected?: () => void;
  disabled?: boolean;
}

export function CorrectMetadataMatch({ mediaType, libraryID, currentTMDBID, title, onCorrected, disabled }: Props) {
  const [open, setOpen] = useState(false);
  const [input, setInput] = useState(title);
  const [query, setQuery] = useState('');
  const [page, setPage] = useState(1);
  const [selected, setSelected] = useState<number>();
  const [saving, setSaving] = useState(false);
  const [saveError, setSaveError] = useState('');
  const navigate = useNavigate();
  const location = useLocation();
  const client = useQueryClient();
  const movieSearch = useSearchMoviesPage(query, page, open && mediaType === 'movie');
  const tvSearch = useSearchTVPage(query, page, open && mediaType === 'tv');
  const search = mediaType === 'movie' ? movieSearch : tvSearch;

  function changeOpen(next: boolean) {
    if (saving) return;
    if (next) {
      setInput(title);
      setQuery('');
      setPage(1);
      setSelected(undefined);
      setSaveError('');
    }
    setOpen(next);
  }

  function submitSearch(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const nextQuery = input.trim();
    if (!nextQuery || saving) return;
    setSelected(undefined);
    setSaveError('');
    setPage(1);
    setQuery(nextQuery);
    if (query === nextQuery && page === 1) void search.refetch();
  }

  function changePage(next: number) {
    setSelected(undefined);
    setSaveError('');
    setPage(next);
  }

  async function applyMatch() {
    if (!selected || saving) return;
    setSaving(true);
    setSaveError('');
    try {
      const result = await metadataMatchApi.correct(mediaType, libraryID, selected);
      const keys = mediaType === 'movie' ? queryKeys.movies : queryKeys.tv;
      for (const id of [currentTMDBID, result.tmdbID]) {
        void client.invalidateQueries({ queryKey: keys.detail(id), exact: true, refetchType: 'none' });
      }
      void client.invalidateQueries({ queryKey: keys.library() });
      void client.invalidateQueries({ queryKey: queryKeys.activity.all });
      onCorrected?.();
      setOpen(false);
      toast.success('TMDB match updated');
      navigate(`/${mediaType}/${result.tmdbID}`, { replace: true, state: location.state });
    } catch (error) {
      setSaveError(error instanceof Error ? error.message : 'Could not update the TMDB match. Try again.');
    } finally {
      setSaving(false);
    }
  }

  return (
    <Dialog open={open} onOpenChange={changeOpen}>
      <DialogTrigger asChild>
        <Button variant="outline" size="lg" className="w-full" disabled={disabled}>Correct TMDB match</Button>
      </DialogTrigger>
      <DialogContent className="max-h-[90dvh] overflow-y-auto sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>Correct TMDB match</DialogTitle>
          <DialogDescription>
            Replace the metadata for {title} with a different TMDB match. Your files and library settings stay in place.
          </DialogDescription>
        </DialogHeader>
        <form onSubmit={submitSearch} className="space-y-2">
          <Label htmlFor="metadata-match-title">Search TMDB by title</Label>
          <div className="flex gap-2">
            <Input id="metadata-match-title" value={input} onChange={event => setInput(event.target.value)} disabled={saving} className="min-w-0" />
            <Button type="submit" variant="secondary" disabled={saving || !input.trim()}>Search</Button>
          </div>
        </form>
        {query && search.isFetching && <p role="status" className="text-sm text-muted-foreground">Searching TMDB…</p>}
        {query && !search.isFetching && search.isError && (
          <p role="alert" className="text-sm text-destructive">Could not search TMDB. Try searching again.</p>
        )}
        {query && !search.isFetching && !search.isError && search.data && (
          <>
            {search.data.items.length === 0 ? (
              <p role="status" className="text-sm text-muted-foreground">No matches for “{query}”. Try a different title.</p>
            ) : (
              <fieldset className="min-w-0 space-y-2" disabled={saving}>
                <legend className="mb-2 text-sm font-medium">Results for “{query}”</legend>
                {search.data.items.map(item => (
                  <label key={item.id} className="flex items-center gap-3 rounded-md border border-input p-2.5 has-[:checked]:border-primary has-[:disabled]:opacity-70">
                    <input
                      type="radio"
                      name="metadata-match"
                      checked={selected === item.id}
                      onChange={() => { setSelected(item.id); setSaveError(''); }}
                      disabled={item.id === currentTMDBID}
                      className="accent-primary"
                    />
                    {item.poster_path && <img src={`https://image.tmdb.org/t/p/w92${item.poster_path}`} alt="" loading="lazy" className="h-12 w-8 rounded object-cover" />}
                    <span className="min-w-0 break-words text-sm">
                      <span className="block font-medium">{item.title}</span>
                      <span className="text-muted-foreground">
                        {item.release_date || item.first_air_date || 'Date unknown'} · TMDB #{item.id}
                        {item.id === currentTMDBID && ' · Current match'}
                      </span>
                    </span>
                  </label>
                ))}
              </fieldset>
            )}
            {search.data.pagination.totalPages > 1 && (
              <div className="flex items-center justify-between gap-2 text-sm">
                <Button variant="outline" size="sm" disabled={saving || page <= 1} onClick={() => changePage(page - 1)}>Previous</Button>
                <span>Page {page} of {search.data.pagination.totalPages}</span>
                <Button variant="outline" size="sm" disabled={saving || page >= search.data.pagination.totalPages} onClick={() => changePage(page + 1)}>Next</Button>
              </div>
            )}
          </>
        )}
        {saveError && <p role="alert" className="text-sm text-destructive">{saveError}</p>}
        <DialogFooter className="gap-2 sm:gap-0">
          <Button variant="outline" onClick={() => changeOpen(false)} disabled={saving}>Cancel</Button>
          <Button onClick={applyMatch} disabled={!selected || saving || search.isFetching || search.isError}>
            {saving ? 'Updating match…' : 'Use selected match'}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

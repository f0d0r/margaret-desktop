import { useCallback, useEffect, useRef, useState } from "react";
import { LibraryService } from "../../../bindings/github.com/f0d0r/margaret-desktop/services";
import type { BookDetails } from "../../../bindings/github.com/f0d0r/margaret-desktop/internal/library/models";

export interface UseBookDetailsResult {
  details: BookDetails | null;
  isLoading: boolean;
  error: string | null;
  reload: () => void;
}

/**
 * Loads the full details of one book for the inspector. A null id means
 * "no selection" and never triggers a request. Stale responses are
 * discarded via a request counter, mirroring useBooks.
 */
export function useBookDetails(bookId: number | null): UseBookDetailsResult {
  const [details, setDetails] = useState<BookDetails | null>(null);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const requestRef = useRef(0);

  const load = useCallback(
    async (id: number | null) => {
      const request = ++requestRef.current;
      if (id == null) {
        setDetails(null);
        setIsLoading(false);
        setError(null);
        return;
      }
      setIsLoading(true);
      setError(null);
      try {
        const result = await LibraryService.GetBookDetails(id);
        if (request !== requestRef.current) return;
        setDetails(result);
      } catch (e) {
        if (request !== requestRef.current) return;
        setError(e instanceof Error ? e.message : String(e));
        setDetails(null);
      } finally {
        if (request === requestRef.current) setIsLoading(false);
      }
    },
    [],
  );

  useEffect(() => {
    void load(bookId);
  }, [bookId, load]);

  const reload = useCallback(() => {
    void load(bookId);
  }, [bookId, load]);

  return { details, isLoading, error, reload };
}

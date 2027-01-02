import { useCallback, useEffect, useRef, useState } from "react";
import { LibraryService } from "../../../bindings/github.com/f0d0r/margaret-desktop/services";
import type { BookListItem } from "../../../bindings/github.com/f0d0r/margaret-desktop/internal/library/models";
import type { BookSort } from "../../components/LibraryToolbar";

const PAGE_SIZE = 100;
const SEARCH_DEBOUNCE_MS = 250;

export interface UseBooksResult {
  books: BookListItem[];
  total: number;
  hasMore: boolean;
  isLoading: boolean;
  isLoadingMore: boolean;
  error: string | null;
  loadMore: () => void;
  reload: () => void;
}

export function useBooks(query: string, sort: BookSort, shelfId: number): UseBooksResult {
  const [books, setBooks] = useState<BookListItem[]>([]);
  const [total, setTotal] = useState(0);
  const [isLoading, setIsLoading] = useState(true);
  const [isLoadingMore, setIsLoadingMore] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [exhausted, setExhausted] = useState(false);
  const [debouncedQuery, setDebouncedQuery] = useState(query);
  const loadingRef = useRef(false);
  const requestRef = useRef(0);

  useEffect(() => {
    const timer = setTimeout(() => setDebouncedQuery(query), SEARCH_DEBOUNCE_MS);
    return () => clearTimeout(timer);
  }, [query]);

  const loadPage = useCallback(async (offset: number, q: string, s: BookSort, id: number) => {
    const request = ++requestRef.current;
    loadingRef.current = true;
    if (offset === 0) {
      setIsLoading(true);
      setExhausted(false);
    } else {
      setIsLoadingMore(true);
    }
    setError(null);
    try {
      const page = await LibraryService.ListBooks({ query: q, sort: s, limit: PAGE_SIZE, offset, shelfId: id });
      if (request !== requestRef.current) return;
      const items = page.items ?? [];
      if (items.length === 0) {
        setExhausted(true);
      }
      setBooks((prev) => {
        if (offset === 0) return items;
        const seen = new Set(prev.map((b) => b.id));
        return [...prev, ...items.filter((b) => !seen.has(b.id))];
      });
      setTotal(page.total);
    } catch (e) {
      if (request !== requestRef.current) return;
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      if (request === requestRef.current) {
        loadingRef.current = false;
        setIsLoading(false);
        setIsLoadingMore(false);
      }
    }
  }, []);

  useEffect(() => {
    void loadPage(0, debouncedQuery, sort, shelfId);
  }, [debouncedQuery, sort, shelfId, loadPage]);

  const hasMore = !exhausted && books.length < total;

  const loadMore = useCallback(() => {
    if (loadingRef.current || exhausted || books.length >= total) return;
    void loadPage(books.length, debouncedQuery, sort, shelfId);
  }, [books.length, total, exhausted, debouncedQuery, sort, shelfId, loadPage]);

  const reload = useCallback(() => {
    void loadPage(0, debouncedQuery, sort, shelfId);
  }, [debouncedQuery, sort, shelfId, loadPage]);

  return { books, total, hasMore, isLoading, isLoadingMore, error, loadMore, reload };
}

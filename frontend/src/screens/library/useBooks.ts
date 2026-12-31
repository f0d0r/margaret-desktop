// SPDX-License-Identifier: AGPL-3.0-or-later

import { useCallback, useEffect, useRef, useState } from "react";
import { LibraryService } from "../../../bindings/github.com/f0d0r/margaret-desktop/services";
import type { BookListItem } from "../../../bindings/github.com/f0d0r/margaret-desktop/internal/library/models";

const PAGE_SIZE = 100;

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

export function useBooks(): UseBooksResult {
  const [books, setBooks] = useState<BookListItem[]>([]);
  const [total, setTotal] = useState(0);
  const [isLoading, setIsLoading] = useState(true);
  const [isLoadingMore, setIsLoadingMore] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [exhausted, setExhausted] = useState(false);
  const loadingRef = useRef(false);

  const loadPage = useCallback(async (offset: number) => {
    if (loadingRef.current) return;
    loadingRef.current = true;
    if (offset === 0) {
      setIsLoading(true);
      setExhausted(false);
    } else {
      setIsLoadingMore(true);
    }
    setError(null);
    try {
      const page = await LibraryService.ListBooks({ query: "", sort: "recent", limit: PAGE_SIZE, offset });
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
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      loadingRef.current = false;
      setIsLoading(false);
      setIsLoadingMore(false);
    }
  }, []);

  useEffect(() => {
    void loadPage(0);
  }, [loadPage]);

  const hasMore = !exhausted && books.length < total;

  const loadMore = useCallback(() => {
    if (loadingRef.current || exhausted || books.length >= total) return;
    void loadPage(books.length);
  }, [books.length, total, exhausted, loadPage]);

  const reload = useCallback(() => {
    void loadPage(0);
  }, [loadPage]);

  return { books, total, hasMore, isLoading, isLoadingMore, error, loadMore, reload };
}

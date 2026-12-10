import { useState, useCallback } from 'react';

interface PaginationOptions {
  page: number;
  limit: number;
  total: number;
}

export function usePagination(initialLimit = 20) {
  const [page, setPage] = useState(() => 1);
  const [limit, setLimit] = useState(() => initialLimit);

  const getTotalPages = useCallback((total: number) => Math.ceil(total / limit), [limit]);

  const goToPage = useCallback((newPage: number) => setPage(newPage), []);
  const nextPage = useCallback((total: number) => setPage(prev => prev < getTotalPages(total) ? prev + 1 : prev), [getTotalPages]);
  const prevPage = useCallback(() => setPage(prev => prev > 1 ? prev - 1 : prev), []);

  return {
    page,
    limit,
    setLimit: useCallback((newLimit: number) => setLimit(newLimit), []),
    goToPage,
    nextPage,
    prevPage,
    getTotalPages,
  };
}

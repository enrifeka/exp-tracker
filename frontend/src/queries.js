// Server state with TanStack Query: cached per filter, refreshed after writes.
import { keepPreviousData, QueryClient, useQuery } from "@tanstack/react-query";
import { api } from "./api.js";

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      refetchOnWindowFocus: false,
      retry: (count, err) => err?.status >= 500 && count < 2,
    },
  },
});

/** After any write: data shown everywhere may have changed. */
export const refreshData = () => queryClient.invalidateQueries();

export const useCategories = () => useQuery({ queryKey: ["categories"], queryFn: api.categories });
export const useCurrencies = () => useQuery({ queryKey: ["currencies"], queryFn: api.currencies });

export const useDashboard = (filter, by) =>
  useQuery({ queryKey: ["dashboard", filter, by], queryFn: () => api.dashboard(filter, by), placeholderData: keepPreviousData });

export const useExpenses = (filter, page = 1, pageSize) =>
  useQuery({
    queryKey: ["expenses", filter, page, pageSize],
    queryFn: () => api.expenses(filter, page, pageSize),
    placeholderData: keepPreviousData,
  });

export const useExpense = (id) =>
  useQuery({ queryKey: ["expense", id], queryFn: () => api.expense(id), enabled: Boolean(id) });

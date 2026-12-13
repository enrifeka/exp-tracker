import { useCallback, useMemo } from "react";
import { useSearchParams } from "react-router-dom";

export const FILTER_KEYS = ["q", "category", "currency", "from", "to"];

/**
 * The expense filter lives in the URL (q, category, currency, from, to, plus
 * by/page), so every view is a shareable link and the back button works.
 */
export function useFilter() {
  const [params, setParams] = useSearchParams();
  const key = params.toString();
  const filter = useMemo(() => {
    const f = {};
    for (const k of FILTER_KEYS) f[k] = params.get(k) || "";
    return f;
  }, [key]); // eslint-disable-line react-hooks/exhaustive-deps

  /** Merge changes into the URL; empty values are dropped, page resets. */
  const update = useCallback(
    (changes, { keepPage = false } = {}) => {
      setParams(
        (prev) => {
          const next = new URLSearchParams(prev);
          for (const [k, v] of Object.entries(changes)) {
            if (v === undefined || v === null || v === "") next.delete(k);
            else next.set(k, String(v));
          }
          if (!keepPage && !("page" in changes)) next.delete("page");
          return next;
        },
        { replace: true },
      );
    },
    [setParams],
  );

  const active = FILTER_KEYS.some((k) => filter[k]);
  return { filter, params, update, active, key };
}

/** Query string for a filter plus extra keys, without empty values. */
export function toQuery(filter, extra = {}) {
  const q = new URLSearchParams();
  for (const [k, v] of Object.entries({ ...filter, ...extra })) {
    if (v !== undefined && v !== null && v !== "") q.set(k, String(v));
  }
  const s = q.toString();
  return s ? "?" + s : "";
}

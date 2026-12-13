import { useCallback, useEffect, useRef, useState } from "react";
import { useSearchParams } from "react-router-dom";

/** Runs an async loader whenever deps change; ignores stale responses. */
export function useLoad(loader, deps) {
  const [state, setState] = useState({ data: null, error: null, loading: true });
  const seq = useRef(0);
  const reload = useCallback(() => {
    const n = ++seq.current;
    setState((s) => ({ ...s, loading: true }));
    loader()
      .then((data) => n === seq.current && setState({ data, error: null, loading: false }))
      .catch((error) => n === seq.current && setState((s) => ({ ...s, error, loading: false })));
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, deps);
  useEffect(reload, [reload]);
  return { ...state, reload };
}

export const FILTER_KEYS = ["q", "category", "currency", "from", "to"];

/** The expense filter lives in the URL, so every view is a shareable link. */
export function useFilter() {
  const [params, setParams] = useSearchParams();
  const filter = {};
  for (const k of FILTER_KEYS) filter[k] = params.get(k) || "";
  return { filter, params, setParams, key: params.toString() };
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

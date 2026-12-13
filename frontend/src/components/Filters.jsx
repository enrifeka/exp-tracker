import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { useAuth } from "../auth.jsx";
import { toQuery, FILTER_KEYS } from "../hooks.js";

/**
 * The shared filter bar: search, category, currency, dates and (on the
 * dashboard) grouping, plus one-click date presets. State lives in the URL.
 */
export default function Filters({ path, filter, by, categories, currencies, setParams }) {
  const { config } = useAuth();
  const [form, setForm] = useState({ ...filter, by: by || "" });
  const filterKey = JSON.stringify(filter) + by;
  useEffect(() => setForm({ ...filter, by: by || "" }), [filterKey]); // eslint-disable-line react-hooks/exhaustive-deps

  const set = (k) => (e) => setForm((f) => ({ ...f, [k]: e.target.value }));
  const apply = (values) => {
    const q = {};
    for (const k of FILTER_KEYS) if (values[k]) q[k] = values[k];
    if (by && values.by) q.by = values.by;
    setParams(q);
  };

  return (
    <>
      <form
        className="filters"
        onSubmit={(e) => {
          e.preventDefault();
          apply(form);
        }}
      >
        <label className="grow">Kërko
          <input type="search" value={form.q} onChange={set("q")} placeholder="përshkrim ose kategori…" />
        </label>
        <label>Kategoria
          <select value={form.category} onChange={set("category")}>
            <option value="">Të gjitha</option>
            {categories.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
          </select>
        </label>
        <label>Monedha
          <select value={form.currency} onChange={set("currency")}>
            <option value="">Të gjitha</option>
            {currencies.map((c) => <option key={c.code} value={c.code}>{c.code}</option>)}
          </select>
        </label>
        <label>Nga
          <input type="date" value={form.from} onChange={set("from")} />
        </label>
        <label>Deri
          <input type="date" value={form.to} onChange={set("to")} />
        </label>
        {by && (
          <label>Grupo sipas
            <select value={form.by} onChange={set("by")}>
              <option value="day">Ditës</option>
              <option value="month">Muajit</option>
              <option value="year">Vitit</option>
            </select>
          </label>
        )}
        <div className="filter-actions">
          <button className="btn primary" type="submit">Filtro</button>
          <Link className="btn" to={path}>Pastro</Link>
        </div>
      </form>
      <nav className="presets" aria-label="Periudha të shpejta">
        {config.presets.map((p) => {
          const active = filter.from === p.from && filter.to === p.to;
          const to = path + toQuery({ ...filter, from: p.from, to: p.to }, by ? { by } : {});
          return (
            <Link key={p.key} to={to} aria-current={active ? "true" : undefined}>{p.label}</Link>
          );
        })}
      </nav>
    </>
  );
}

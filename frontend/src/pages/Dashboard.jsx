import { useMemo } from "react";
import { Link, useNavigate } from "react-router-dom";
import { api } from "../api.js";
import { useFilter, useLoad, toQuery } from "../hooks.js";
import { formatAll, formatPercent, periodLabel, periodRange } from "../lib/format.js";
import Alert from "../components/Alert.jsx";
import BarChart from "../components/BarChart.jsx";
import Filters from "../components/Filters.jsx";

const AVG_LABEL = { day: "ditë", month: "muaj", year: "vit" };

export default function Dashboard() {
  const { filter, params, setParams, key } = useFilter();
  const requestedBy = params.get("by") || "month";
  const navigate = useNavigate();
  const ref = useLoad(() => Promise.all([api.categories(), api.currencies()]), []);
  const { data, error, loading } = useLoad(() => api.dashboard(filter, requestedBy), [key]);

  const by = data?.by || requestedBy;
  const periods = data?.periods ?? [];
  const cats = data?.chartCategories ?? [];
  const time = useMemo(
    () => ({ labels: periods.map((p) => periodLabel(p.label, by)), values: periods.map((p) => p.cents / 100) }),
    [periods, by],
  );
  const catChart = useMemo(() => ({ labels: cats.map((c) => c.name), values: cats.map((c) => c.cents / 100) }), [cats]);

  const listURL = (extra) => "/expenses" + toQuery(filter, extra);
  const top = data?.categories[0];

  return (
    <>
      <h1>Paneli</h1>
      <Filters
        path="/"
        filter={filter}
        by={by}
        categories={ref.data?.[0] ?? []}
        currencies={ref.data?.[1] ?? []}
        setParams={setParams}
      />
      <Alert error={error || ref.error} />
      {data?.note && <p className="note">{data.note}</p>}

      {!data ? (
        loading && <p className="hint">Duke u ngarkuar…</p>
      ) : data.summary.count === 0 ? (
        <div className="empty">
          <p>Nuk ka shpenzime për këtë filtër.</p>
          <p>
            <Link className="btn primary" to="/expenses/new">Shto shpenzimin e parë</Link>{" "}
            <Link className="btn" to="/import">Importo nga CSV</Link>
          </p>
        </div>
      ) : (
        <div className={loading ? "loading" : undefined}>
          <section className="tiles">
            <div className="tile">
              <div className="tile-label">Totali</div>
              <div className="tile-value">{formatAll(data.summary.totalCents)}</div>
              <div className="tile-sub">{data.summary.first} – {data.summary.last}</div>
            </div>
            <div className="tile">
              <div className="tile-label">Mesatarja për {AVG_LABEL[by]}</div>
              <div className="tile-value">{formatAll(data.averageCents)}</div>
            </div>
            <div className="tile">
              <div className="tile-label">Nr. shpenzimesh</div>
              <div className="tile-value">{data.summary.count}</div>
            </div>
            {top && (
              <div className="tile">
                <div className="tile-label">Kategoria kryesore</div>
                <div className="tile-value">{top.name}</div>
                <div className="tile-sub">{formatAll(top.cents)} · {formatPercent(top.share)}</div>
              </div>
            )}
          </section>

          <section className="card">
            <h2>Shpenzimet në kohë <small>(në ALL)</small></h2>
            <div className="chart-box tall">
              <BarChart
                label="Shpenzimet në kohë"
                labels={time.labels}
                values={time.values}
                tooltip={(i) => formatAll(periods[i].cents)}
                onSelect={(i) => navigate(listURL(periodRange(periods[i].label, by, filter)))}
              />
            </div>
            <p className="hint">Kliko një shtyllë për të parë shpenzimet e asaj periudhe.</p>
          </section>

          <div className="grid-2">
            <section className="card">
              <h2>Sipas kategorive <small>(në ALL)</small></h2>
              <div className="chart-box" style={{ height: Math.max(160, cats.length * 34 + 40) }}>
                <BarChart
                  horizontal
                  label="Shpenzimet sipas kategorive"
                  labels={catChart.labels}
                  values={catChart.values}
                  tooltip={(i) => [formatAll(cats[i].cents), `${formatPercent(cats[i].share)} · ${cats[i].count} shpenzime`]}
                  onSelect={(i) => cats[i].id && navigate(listURL({ category: cats[i].id }))}
                />
              </div>
            </section>
            <section className="card">
              <h2>Tabela e kategorive</h2>
              <table>
                <thead>
                  <tr><th>Kategoria</th><th className="num">Nr.</th><th className="num">Totali</th><th className="num">%</th></tr>
                </thead>
                <tbody>
                  {data.categories.map((c) => (
                    <tr key={c.id}>
                      <td><Link to={listURL({ category: c.id })}>{c.name}</Link></td>
                      <td className="num">{c.count}</td>
                      <td className="num">{formatAll(c.cents)}</td>
                      <td className="num">{formatPercent(c.share)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </section>
          </div>
        </div>
      )}
    </>
  );
}

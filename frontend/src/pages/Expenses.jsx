import { Link } from "react-router-dom";
import { api } from "../api.js";
import { useFilter, useLoad, toQuery, FILTER_KEYS } from "../hooks.js";
import { formatAll, formatAmount } from "../lib/format.js";
import Alert from "../components/Alert.jsx";
import Filters from "../components/Filters.jsx";

export default function Expenses() {
  const { filter, params, setParams, key } = useFilter();
  const page = Math.max(1, parseInt(params.get("page"), 10) || 1);
  const ref = useLoad(() => Promise.all([api.categories(), api.currencies()]), []);
  const { data, error, loading } = useLoad(() => api.expenses(filter, page), [key]);
  const filtering = FILTER_KEYS.some((k) => filter[k]);
  const pageURL = (n) => "/expenses" + toQuery(filter, { page: n > 1 ? n : "" });

  return (
    <>
      <h1>Shpenzimet</h1>
      <Filters
        path="/expenses"
        filter={filter}
        categories={ref.data?.[0] ?? []}
        currencies={ref.data?.[1] ?? []}
        setParams={setParams}
      />
      <Alert error={error || ref.error} />

      {!data ? (
        loading && <p className="hint">Duke u ngarkuar…</p>
      ) : (
        <div className={loading ? "loading" : undefined}>
          <div className="summary-bar">
            <span><strong>{data.summary.count}</strong> shpenzime{filtering && " që përputhen"}</span>
            <span>Totali: <strong>{formatAll(data.summary.totalCents)}</strong></span>
            {data.summary.count > 0 && <Link to={"/" + toQuery(filter)}>Shiko grafikët për këtë filtër →</Link>}
          </div>

          {data.items.length ? (
            <>
              <div className="table-wrap">
                <table>
                  <thead>
                    <tr>
                      <th>Data</th><th>Kategoria</th><th>Përshkrimi</th>
                      <th className="num">Shuma</th><th className="num">Në ALL</th><th></th>
                    </tr>
                  </thead>
                  <tbody>
                    {data.items.map((e) => (
                      <tr key={e.id}>
                        <td className="nowrap">{e.date}</td>
                        <td><span className="tag">{e.categoryName}</span></td>
                        <td>{e.description}</td>
                        <td className="num">{formatAmount(e.amountCents, e.currency)}</td>
                        <td className="num muted">{e.currency !== "ALL" && formatAll(e.allCents)}</td>
                        <td className="actions"><Link to={`/expenses/${e.id}/edit`}>Ndrysho</Link></td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
              {data.pages > 1 && (
                <nav className="pager">
                  {page > 1 && <Link className="btn" to={pageURL(page - 1)}>← Para</Link>}
                  <span>Faqja {page} nga {data.pages}</span>
                  {page < data.pages && <Link className="btn" to={pageURL(page + 1)}>Pas →</Link>}
                </nav>
              )}
            </>
          ) : (
            <div className="empty"><p>Nuk u gjet asnjë shpenzim.</p></div>
          )}
        </div>
      )}
    </>
  );
}

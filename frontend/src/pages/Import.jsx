import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { api } from "../api.js";
import { formatAmount } from "../lib/format.js";

function RowsTable({ rows }) {
  return (
    <div className="table-wrap">
      <table>
        <thead>
          <tr><th>Rreshti</th><th>Data</th><th>Kategoria</th><th>Përshkrimi</th><th className="num">Shuma</th></tr>
        </thead>
        <tbody>
          {rows.map((r) => (
            <tr key={r.line}>
              <td className="muted">{r.line}</td>
              <td>{r.date}</td>
              <td>{r.category || "Të tjera"}</td>
              <td>{r.description}</td>
              <td className="num">{formatAmount(r.amountCents, r.currency)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

export default function Import() {
  const navigate = useNavigate();
  const [file, setFile] = useState(null);
  const [dry, setDry] = useState(true);
  const [busy, setBusy] = useState(false);
  const [result, setResult] = useState(null); // dry-run preview
  const [failure, setFailure] = useState(null); // { message, errors, moreErrors, fileName }

  async function submit(e) {
    e.preventDefault();
    if (!file) return;
    setBusy(true);
    setResult(null);
    setFailure(null);
    try {
      const res = await api.importCsv(file, dry);
      if (dry) {
        setResult(res);
      } else {
        let msg = `U importuan ${res.inserted} shpenzime nga ${res.fileName}`;
        if (res.income?.length) msg += ` · ${res.income.length} rreshta të ardhurash u kapërcyen`;
        if (res.newCategories.length) msg += ` · ${res.newCategories.length} kategori të reja: ${res.newCategories.join(", ")}`;
        navigate("/expenses", { state: { flash: msg } });
      }
    } catch (err) {
      setFailure({ message: err.message, errors: err.body.errors || [], moreErrors: err.body.moreErrors || 0, fileName: err.body.fileName });
    } finally {
      setBusy(false);
    }
  }

  const p = result?.preview;
  return (
    <>
      <h1>Importo shpenzime historike</h1>

      {failure && (
        <div className="flash err" role="alert">
          <strong>Skedari{failure.fileName && ` ${failure.fileName}`} nuk u importua.</strong> Asgjë nuk u shtua në databazë.
          {failure.errors.length > 0 ? (
            <>
              {" "}Rregullo këto rreshta dhe provo sërish:
              <ul>{failure.errors.map((m, i) => <li key={i}>{m}</li>)}</ul>
              {failure.moreErrors > 0 && <p>…dhe {failure.moreErrors} gabime të tjera.</p>}
            </>
          ) : (
            <> {failure.message}</>
          )}
        </div>
      )}

      {p && (
        <section className="card">
          <h2>Kontrolli i {result.fileName}: gjithçka në rregull</h2>
          <p>
            <strong>{p.count}</strong> rreshta, nga {p.first} deri më {p.last}. Totali:{" "}
            {Object.entries(p.byCurrency).sort().map(([code, cents]) => (
              <span key={code}><span className="tag">{formatAmount(cents, code)}</span> </span>
            ))}
          </p>
          <RowsTable rows={p.sample} />
          {result.income?.length > 0 && (
            <>
              <h2 className="spaced">Të ardhura që nuk do importohen ({result.income.length})</h2>
              <p className="hint">Skedari ka shuma negative (shpenzime) dhe pozitive. Rreshtat pozitivë janë të ardhura dhe kapërcehen.</p>
              <RowsTable rows={result.income} />
            </>
          )}
          <p className="hint">Nëse duket mirë, hiqe shenjën "Vetëm kontrollo" dhe ngarkoje përsëri.</p>
        </section>
      )}

      <section className="card narrow">
        <form onSubmit={submit} className="stack">
          <label>Skedari CSV
            <input type="file" accept=".csv,.txt,text/csv" required onChange={(e) => setFile(e.target.files[0] || null)} />
          </label>
          <label className="check">
            <input type="checkbox" checked={dry} onChange={(e) => setDry(e.target.checked)} /> Vetëm kontrollo (mos shto asgjë ende)
          </label>
          <div><button className="btn primary" type="submit" disabled={busy || !file}>{busy ? "Duke ngarkuar…" : "Ngarko"}</button></div>
        </form>
      </section>

      <section className="card">
        <h2>Formati</h2>
        <p>
          Rreshti i parë duhet të ketë emrat e kolonave (shqip ose anglisht, në çdo renditje). Ndarësi <code>,</code>{" "}
          <code>;</code> ose tab gjendet automatikisht.
        </p>
        <table>
          <thead><tr><th>Kolona</th><th>Detyrueshme</th><th>Shënime</th></tr></thead>
          <tbody>
            <tr><td><code>data</code> / <code>date</code></td><td>Po</td><td>2024-03-31, 31/03/2024, 31.03.2024 (dita para muajit)</td></tr>
            <tr><td><code>shuma</code> / <code>amount</code></td><td>Po</td><td>1500, 1.500, 12,50, 1 234,50</td></tr>
            <tr><td><code>monedha</code> / <code>currency</code></td><td>Jo</td><td>Bosh = ALL. Duhet të ekzistojë te Monedhat.</td></tr>
            <tr><td><code>kategoria</code> / <code>category</code></td><td>Jo</td><td>Krijohet automatikisht nëse s'ekziston. Bosh = "Të tjera".</td></tr>
            <tr><td><code>pershkrimi</code> / <code>description</code></td><td>Jo</td><td></td></tr>
            <tr><td><code>kursi</code> / <code>rate</code></td><td>Jo</td><td>Kursi historik në ALL; bosh = kursi aktual.</td></tr>
          </tbody>
        </table>
        <pre>{`data;shuma;monedha;kategoria;pershkrimi
31/03/2024;1500;;Ushqim;Market
01/04/2024;12,50;EUR;Transport;Taksi`}</pre>
        <p className="hint">Importimi i të njëjtit skedar dy herë i dyfishon shpenzimet.</p>
      </section>
    </>
  );
}

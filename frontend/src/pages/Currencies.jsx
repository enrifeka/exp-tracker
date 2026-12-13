import { useState } from "react";
import { Link } from "react-router-dom";
import { api } from "../api.js";
import { useLoad } from "../hooks.js";
import Alert from "../components/Alert.jsx";

function CurrencyRow({ cur, onDone, onError }) {
  const [f, setF] = useState({ name: cur.name, symbol: cur.symbol, rateToAll: String(cur.rateToAll) });
  const set = (k) => (e) => setF((v) => ({ ...v, [k]: e.target.value }));
  async function save(e) {
    e.preventDefault();
    try {
      await api.saveCurrency({ code: cur.code, ...f });
      onDone("Monedha u ruajt");
    } catch (err) {
      onError(err);
    }
  }
  async function remove() {
    if (!window.confirm("Ta fshij monedhën?")) return;
    try {
      await api.deleteCurrency(cur.code);
      onDone("Monedha u fshi");
    } catch (err) {
      onError(err);
    }
  }
  const formId = `cur-${cur.code}`;
  return (
    <tr>
      <td><strong>{cur.code}</strong>{cur.isBase && <> <span className="tag">bazë</span></>}</td>
      <td><input form={formId} value={f.name} onChange={set("name")} aria-label="Emri" /></td>
      <td><input form={formId} value={f.symbol} onChange={set("symbol")} className="xs" aria-label="Simboli" /></td>
      <td>
        <input form={formId} value={f.rateToAll} onChange={set("rateToAll")} className="sm" inputMode="decimal"
          readOnly={cur.isBase} aria-label="Kursi" />
      </td>
      <td>
        <form id={formId} onSubmit={save}><button className="btn small" type="submit">Ruaj</button></form>
      </td>
      <td className="num"><Link to={`/expenses?currency=${cur.code}`}>{cur.inUse}</Link></td>
      <td className="actions">
        {!cur.isBase && cur.inUse === 0 && (
          <button className="btn small danger" type="button" onClick={remove}>Fshi</button>
        )}
      </td>
    </tr>
  );
}

export default function Currencies() {
  const { data, error, reload } = useLoad(() => api.currencies(), []);
  const empty = { code: "", name: "", symbol: "", rateToAll: "" };
  const [form, setForm] = useState(empty);
  const [msg, setMsg] = useState({ ok: "", err: null });
  const set = (k) => (e) => setForm((v) => ({ ...v, [k]: e.target.value }));

  const done = (ok) => {
    setMsg({ ok, err: null });
    reload();
  };
  const fail = (err) => setMsg({ ok: "", err });

  async function add(e) {
    e.preventDefault();
    try {
      await api.saveCurrency(form);
      setForm(empty);
      done("Monedha u ruajt");
    } catch (err) {
      fail(err);
    }
  }

  return (
    <>
      <h1>Monedhat</h1>
      {msg.ok && <div className="flash ok" role="status">{msg.ok}</div>}
      <Alert error={msg.err || error} />
      <p className="hint">
        ALL është monedha bazë. Kursi tregon sa Lek vlen 1 njësi e monedhës. Çdo shpenzim ruan kursin e ditës kur u regjistrua,
        kështu që ndryshimi i kursit këtu prek vetëm shpenzimet e reja.
      </p>

      {data && (
        <section className="card">
          <div className="table-scroll">
            <table>
              <thead>
                <tr>
                  <th>Kodi</th><th>Emri</th><th>Simboli</th><th>1 njësi = ? ALL</th><th></th>
                  <th className="num">Përdorime</th><th></th>
                </tr>
              </thead>
              <tbody>
                {data.map((c) => (
                  <CurrencyRow key={`${c.code}:${c.rateToAll}:${c.name}:${c.symbol}`} cur={c} onDone={done} onError={fail} />
                ))}
              </tbody>
            </table>
          </div>
        </section>
      )}

      <section className="card">
        <h2>Shto monedhë</h2>
        <form onSubmit={add} className="row">
          <label>Kodi <input value={form.code} onChange={set("code")} required maxLength={3} className="xs" placeholder="CHF" /></label>
          <label className="grow">Emri <input value={form.name} onChange={set("name")} placeholder="Frank zviceran" /></label>
          <label>Simboli <input value={form.symbol} onChange={set("symbol")} className="xs" placeholder="Fr" /></label>
          <label>Kursi në ALL
            <input value={form.rateToAll} onChange={set("rateToAll")} required inputMode="decimal" className="sm" placeholder="105" />
          </label>
          <button className="btn primary" type="submit">Shto</button>
        </form>
      </section>
    </>
  );
}

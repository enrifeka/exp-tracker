import { useState } from "react";
import { Link } from "react-router-dom";
import { api } from "../api.js";
import { useLoad } from "../hooks.js";
import { formatAll } from "../lib/format.js";
import Alert from "../components/Alert.jsx";

function CategoryRow({ cat, onDone, onError }) {
  const [name, setName] = useState(cat.name);
  async function rename(e) {
    e.preventDefault();
    try {
      await api.renameCategory(cat.id, name);
      onDone("Kategoria u riemërtua");
    } catch (err) {
      onError(err);
    }
  }
  async function remove() {
    if (!window.confirm("Ta fshij kategorinë?")) return;
    try {
      await api.deleteCategory(cat.id);
      onDone("Kategoria u fshi");
    } catch (err) {
      onError(err);
    }
  }
  return (
    <tr>
      <td>
        <form onSubmit={rename} className="inline">
          <input value={name} onChange={(e) => setName(e.target.value)} required aria-label="Emri i kategorisë" />
          <button className="btn small" type="submit" disabled={name.trim() === cat.name}>Riemërto</button>
        </form>
      </td>
      <td className="num"><Link to={`/expenses?category=${cat.id}`}>{cat.count}</Link></td>
      <td className="num">{formatAll(cat.totalCents)}</td>
      <td className="actions">
        {cat.count === 0 ? (
          <button className="btn small danger" type="button" onClick={remove}>Fshi</button>
        ) : (
          <span className="muted" title="Ka shpenzime të lidhura">—</span>
        )}
      </td>
    </tr>
  );
}

export default function Categories() {
  const { data, error, reload } = useLoad(() => api.categories(), []);
  const [name, setName] = useState("");
  const [msg, setMsg] = useState({ ok: "", err: null });

  const done = (ok) => {
    setMsg({ ok, err: null });
    reload();
  };
  const fail = (err) => setMsg({ ok: "", err });

  async function create(e) {
    e.preventDefault();
    try {
      await api.createCategory(name);
      setName("");
      done("Kategoria u shtua");
    } catch (err) {
      fail(err);
    }
  }

  return (
    <>
      <h1>Kategoritë</h1>
      {msg.ok && <div className="flash ok" role="status">{msg.ok}</div>}
      <Alert error={msg.err || error} />
      <section className="card">
        <form onSubmit={create} className="row">
          <label className="grow">Kategori e re
            <input value={name} onChange={(e) => setName(e.target.value)} required placeholder="p.sh. Kafe" />
          </label>
          <button className="btn primary" type="submit">Shto</button>
        </form>
      </section>

      {data && (
        <section className="card">
          {data.length === 0 ? (
            <p className="hint">Nuk ke ende kategori. Shto një më sipër ose importo një CSV.</p>
          ) : (
            <table>
              <thead>
                <tr><th>Emri</th><th className="num">Nr. shpenzimesh</th><th className="num">Totali</th><th></th></tr>
              </thead>
              <tbody>
                {data.map((c) => (
                  <CategoryRow key={`${c.id}:${c.name}`} cat={c} onDone={done} onError={fail} />
                ))}
              </tbody>
            </table>
          )}
        </section>
      )}
    </>
  );
}

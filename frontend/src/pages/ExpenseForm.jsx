import { useEffect, useRef, useState } from "react";
import { Link, useLocation, useNavigate, useParams, useSearchParams } from "react-router-dom";
import { api } from "../api.js";
import { useLoad } from "../hooks.js";
import { formatAmount, inputValue, today } from "../lib/format.js";
import Alert from "../components/Alert.jsx";

// Add and edit. After adding, the form comes back with the same date,
// currency and category, which makes entering several receipts quick.
export default function ExpenseForm() {
  const { id } = useParams();
  const editing = Boolean(id);
  const [params] = useSearchParams();
  const navigate = useNavigate();
  const loc = useLocation();
  const amountRef = useRef(null);

  const ref = useLoad(() => Promise.all([api.categories(), api.currencies()]), []);
  const existing = useLoad(() => (editing ? api.expense(id) : Promise.resolve(null)), [id]);

  const blank = () => ({
    amount: "",
    currency: params.get("currency") || "ALL",
    categoryId: params.get("category") || "",
    date: params.get("date") || today(),
    description: "",
  });
  const [form, setForm] = useState(blank);
  const [error, setError] = useState(null);
  const [busy, setBusy] = useState(false);

  // Reset the form for each visit to /expenses/new (also after "Shto").
  useEffect(() => {
    if (!editing) {
      setForm(blank());
      setError(null);
      amountRef.current?.focus();
    }
  }, [loc.key]); // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    const e = existing.data;
    if (e) {
      setForm({
        amount: inputValue(e.amountCents), currency: e.currency, categoryId: String(e.categoryId),
        date: e.date, description: e.description,
      });
    }
  }, [existing.data]);

  const set = (k) => (e) => setForm((f) => ({ ...f, [k]: e.target.value }));

  async function submit(e) {
    e.preventDefault();
    setBusy(true);
    setError(null);
    const body = { ...form, categoryId: Number(form.categoryId) || 0 };
    try {
      if (editing) {
        await api.updateExpense(id, body);
        navigate("/expenses", { state: { flash: "Shpenzimi u ndryshua" } });
      } else {
        const saved = await api.createExpense(body);
        const q = new URLSearchParams({ date: saved.date, currency: saved.currency, category: saved.categoryId });
        navigate("/expenses/new?" + q, { state: { flash: "U shtua: " + formatAmount(saved.amountCents, saved.currency) } });
      }
    } catch (err) {
      setError(err);
    } finally {
      setBusy(false);
    }
  }

  async function remove() {
    if (!window.confirm("Ta fshij këtë shpenzim?")) return;
    try {
      await api.deleteExpense(id);
      navigate("/expenses", { state: { flash: "Shpenzimi u fshi" } });
    } catch (err) {
      setError(err);
    }
  }

  if (editing && existing.error) {
    return <><h1>Ndrysho shpenzimin</h1><Alert error={existing.error} /><Link className="btn" to="/expenses">Kthehu te lista</Link></>;
  }
  const [categories, currencies] = ref.data ?? [[], []];

  return (
    <>
      <h1>{editing ? "Ndrysho shpenzimin" : "Shto shpenzim"}</h1>
      <Alert error={error || ref.error} />
      <section className="card narrow">
        <form onSubmit={submit} className="stack">
          <div className="row">
            <label className="grow">Shuma
              <input
                ref={amountRef} value={form.amount} onChange={set("amount")} inputMode="decimal"
                autoComplete="off" required autoFocus placeholder="p.sh. 1500 ose 12,50"
              />
            </label>
            <label>Monedha
              <select value={form.currency} onChange={set("currency")}>
                {currencies.map((c) => (
                  <option key={c.code} value={c.code}>{c.code}{c.symbol && ` (${c.symbol})`}</option>
                ))}
              </select>
            </label>
          </div>
          <label>Kategoria
            <select value={form.categoryId} onChange={set("categoryId")} required>
              <option value="">— zgjidh —</option>
              {categories.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
            </select>
          </label>
          <label>Data
            <input type="date" value={form.date} onChange={set("date")} required />
          </label>
          <label>Përshkrimi
            <input value={form.description} onChange={set("description")} placeholder="opsionale" />
          </label>
          <div className="row">
            <button className="btn primary" type="submit" disabled={busy || (editing && existing.loading)}>
              {editing ? "Ruaj ndryshimet" : "Shto"}
            </button>
            <Link className="btn" to="/expenses">Anulo</Link>
          </div>
        </form>
        {editing && (
          <div className="danger-zone">
            <button className="btn danger" type="button" onClick={remove}>Fshi shpenzimin</button>
          </div>
        )}
        <p className="hint">
          Kategori të reja shtohen te <Link to="/categories">Kategoritë</Link>. Kursi i monedhës ruhet bashkë me shpenzimin.
        </p>
      </section>
    </>
  );
}

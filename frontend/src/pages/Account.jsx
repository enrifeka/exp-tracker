import { useState } from "react";
import { api } from "../api.js";
import { useAuth } from "../auth.jsx";
import Alert from "../components/Alert.jsx";

export default function Account() {
  const { user, config } = useAuth();
  const empty = { current: "", password: "", confirm: "" };
  const [f, setF] = useState(empty);
  const [error, setError] = useState(null);
  const [ok, setOk] = useState("");
  const [busy, setBusy] = useState(false);
  const set = (k) => (e) => setF((v) => ({ ...v, [k]: e.target.value }));

  async function submit(e) {
    e.preventDefault();
    setError(null);
    setOk("");
    if (f.password !== f.confirm) return setError("Fjalëkalimet e reja nuk përputhen");
    setBusy(true);
    try {
      await api.changePassword(f.current, f.password, f.confirm);
      setF(empty);
      setOk("Fjalëkalimi u ndryshua. Pajisjet e tjera u nxorën nga llogaria.");
    } catch (err) {
      setError(err);
    } finally {
      setBusy(false);
    }
  }

  const min = config.minPasswordLen;
  return (
    <>
      <h1>Llogaria</h1>
      {ok && <div className="flash ok" role="status">{ok}</div>}
      <Alert error={error} />
      <section className="card narrow">
        <p>Je i loguar si <strong>{user.email}</strong>.</p>
      </section>
      <section className="card narrow">
        <h2>Ndrysho fjalëkalimin</h2>
        <form onSubmit={submit} className="stack">
          <input type="email" value={user.email} autoComplete="username" hidden readOnly />
          <label>Fjalëkalimi aktual
            <input type="password" value={f.current} onChange={set("current")} autoComplete="current-password" required />
          </label>
          <label>Fjalëkalimi i ri <small>(të paktën {min} karaktere)</small>
            <input type="password" value={f.password} onChange={set("password")} minLength={min} autoComplete="new-password" required />
          </label>
          <label>Përsërit fjalëkalimin e ri
            <input type="password" value={f.confirm} onChange={set("confirm")} minLength={min} autoComplete="new-password" required />
          </label>
          <div><button className="btn primary" type="submit" disabled={busy}>Ruaj</button></div>
        </form>
        <p className="hint">Pas ndryshimit, të gjitha pajisjet e tjera nxirren nga llogaria.</p>
      </section>
      <p className="hint">Monedhat dhe kurset janë të përbashkëta për të gjitha llogaritë; kategoritë dhe shpenzimet janë vetëm të tuat.</p>
    </>
  );
}

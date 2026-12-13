import { useState } from "react";
import { Link, Navigate, useNavigate } from "react-router-dom";
import { api } from "../api.js";
import { useAuth } from "../auth.jsx";
import Alert from "../components/Alert.jsx";

export default function Register() {
  const { user, setUser, config } = useAuth();
  const navigate = useNavigate();
  const [f, setF] = useState({ email: "", password: "", confirm: "" });
  const [error, setError] = useState(null);
  const [busy, setBusy] = useState(false);
  const set = (k) => (e) => setF((v) => ({ ...v, [k]: e.target.value }));

  if (user && !busy) return <Navigate to="/" replace />;

  async function submit(e) {
    e.preventDefault();
    setError(null);
    if (f.password !== f.confirm) return setError("Fjalëkalimet nuk përputhen");
    setBusy(true);
    try {
      const res = await api.register(f.email, f.password, f.confirm);
      setUser(res.user);
      navigate("/categories", { replace: true, state: { flash: "Llogaria u krijua. Fillo duke shtuar kategoritë e tua." } });
    } catch (err) {
      setError(err);
      setBusy(false);
    }
  }

  const min = config.minPasswordLen;
  return (
    <div className="auth">
      <h1>Krijo llogari</h1>
      <Alert error={error} />
      <section className="card">
        <form onSubmit={submit} className="stack">
          <label>Email
            <input type="email" value={f.email} onChange={set("email")} autoComplete="username" required autoFocus />
          </label>
          <label>Fjalëkalimi <small>(të paktën {min} karaktere)</small>
            <input type="password" value={f.password} onChange={set("password")} minLength={min} autoComplete="new-password" required />
          </label>
          <label>Përsërit fjalëkalimin
            <input type="password" value={f.confirm} onChange={set("confirm")} minLength={min} autoComplete="new-password" required />
          </label>
          <button className="btn primary" type="submit" disabled={busy}>Krijo llogarinë</button>
        </form>
      </section>
      <p className="alt">Ke llogari? <Link to="/login">Hyr</Link></p>
    </div>
  );
}

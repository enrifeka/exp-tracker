import { useState } from "react";
import { useNavigate, useSearchParams } from "react-router-dom";
import { api } from "../api.js";
import { useAuth } from "../auth.jsx";
import { useLoad } from "../hooks.js";
import Alert from "../components/Alert.jsx";

// Page for links made with `exp-tracker user reset-link <email>`.
export default function Reset() {
  const { setUser, config } = useAuth();
  const [params] = useSearchParams();
  const token = params.get("token") || "";
  const navigate = useNavigate();
  const info = useLoad(() => api.resetInfo(token), [token]);
  const [f, setF] = useState({ password: "", confirm: "" });
  const [error, setError] = useState(null);
  const [busy, setBusy] = useState(false);
  const set = (k) => (e) => setF((v) => ({ ...v, [k]: e.target.value }));

  async function submit(e) {
    e.preventDefault();
    setError(null);
    if (f.password !== f.confirm) return setError("Fjalëkalimet nuk përputhen");
    setBusy(true);
    try {
      const res = await api.resetPassword(token, f.password, f.confirm);
      setUser(res.user);
      navigate("/", { replace: true, state: { flash: "Fjalëkalimi u vendos. Mirë se erdhe!" } });
    } catch (err) {
      setError(err);
      setBusy(false);
    }
  }

  const invalid = info.error || error?.status === 410;
  const min = config.minPasswordLen;
  return (
    <div className="auth">
      <h1>Vendos fjalëkalimin</h1>
      <Alert error={error || info.error} />
      {info.loading ? (
        <p className="alt">Duke kontrolluar linkun…</p>
      ) : invalid ? (
        <p className="alt">Krijo një link të ri me <code>exp-tracker user reset-link &lt;email&gt;</code>.</p>
      ) : (
        <section className="card">
          <form onSubmit={submit} className="stack">
            <label>Email
              <input type="email" value={info.data.email} autoComplete="username" readOnly />
            </label>
            <label>Fjalëkalimi i ri <small>(të paktën {min} karaktere)</small>
              <input type="password" value={f.password} onChange={set("password")} minLength={min} autoComplete="new-password" required autoFocus />
            </label>
            <label>Përsërit fjalëkalimin
              <input type="password" value={f.confirm} onChange={set("confirm")} minLength={min} autoComplete="new-password" required />
            </label>
            <button className="btn primary" type="submit" disabled={busy}>Ruaj dhe hyr</button>
          </form>
        </section>
      )}
    </div>
  );
}

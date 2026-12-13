import { Navigate, Route, Routes, useLocation } from "react-router-dom";
import { useAuth } from "./auth.jsx";
import Layout from "./components/Layout.jsx";
import Login from "./pages/Login.jsx";
import Register from "./pages/Register.jsx";
import Reset from "./pages/Reset.jsx";
import Dashboard from "./pages/Dashboard.jsx";
import Expenses from "./pages/Expenses.jsx";
import ExpenseForm from "./pages/ExpenseForm.jsx";
import Categories from "./pages/Categories.jsx";
import Currencies from "./pages/Currencies.jsx";
import Import from "./pages/Import.jsx";
import Account from "./pages/Account.jsx";
import NotFound from "./pages/NotFound.jsx";

function RequireUser({ children }) {
  const { user } = useAuth();
  const loc = useLocation();
  if (!user) {
    const next = loc.pathname === "/" ? "" : "?next=" + encodeURIComponent(loc.pathname + loc.search);
    return <Navigate to={"/login" + next} replace />;
  }
  return children;
}

export default function App() {
  const { loading, error, config } = useAuth();
  if (loading) return <div className="boot">Duke u ngarkuar…</div>;
  if (error) return <div className="boot err">Serveri nuk u arrit: {error}</div>;

  return (
    <Routes>
      <Route element={<Layout />}>
        <Route path="/login" element={<Login />} />
        {config.signup && <Route path="/register" element={<Register />} />}
        <Route path="/reset" element={<Reset />} />

        <Route path="/" element={<RequireUser><Dashboard /></RequireUser>} />
        <Route path="/expenses" element={<RequireUser><Expenses /></RequireUser>} />
        <Route path="/expenses/new" element={<RequireUser><ExpenseForm /></RequireUser>} />
        <Route path="/expenses/:id/edit" element={<RequireUser><ExpenseForm /></RequireUser>} />
        <Route path="/categories" element={<RequireUser><Categories /></RequireUser>} />
        <Route path="/currencies" element={<RequireUser><Currencies /></RequireUser>} />
        <Route path="/import" element={<RequireUser><Import /></RequireUser>} />
        <Route path="/account" element={<RequireUser><Account /></RequireUser>} />
        <Route path="*" element={<NotFound />} />
      </Route>
    </Routes>
  );
}

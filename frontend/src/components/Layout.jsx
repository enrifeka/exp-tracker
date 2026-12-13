import { useEffect } from "react";
import { Link, NavLink, Outlet, useLocation, useNavigate } from "react-router-dom";
import { useAuth } from "../auth.jsx";

const TITLES = {
  "/": "Paneli",
  "/expenses": "Shpenzimet",
  "/expenses/new": "Shto shpenzim",
  "/categories": "Kategoritë",
  "/currencies": "Monedhat",
  "/import": "Importo",
  "/account": "Llogaria",
  "/login": "Hyr",
  "/register": "Krijo llogari",
  "/reset": "Vendos fjalëkalimin",
};

export default function Layout() {
  const { user, logout } = useAuth();
  const loc = useLocation();
  const navigate = useNavigate();
  const flash = loc.state?.flash;

  useEffect(() => {
    const t = TITLES[loc.pathname] || (loc.pathname.endsWith("/edit") ? "Ndrysho shpenzimin" : "");
    document.title = (t ? t + " · " : "") + "Shpenzimet";
  }, [loc.pathname]);

  async function onLogout() {
    await logout();
    navigate("/login", { replace: true });
  }

  return (
    <>
      <header className="topbar">
        <Link className="brand" to="/">Shpenzimet</Link>
        {user && (
          <>
            <nav>
              <NavLink to="/" end>Paneli</NavLink>
              <NavLink to="/expenses" end>Lista</NavLink>
              <NavLink to="/categories">Kategoritë</NavLink>
              <NavLink to="/currencies">Monedhat</NavLink>
              <NavLink to="/import">Importo</NavLink>
            </nav>
            <Link className="btn primary" to="/expenses/new">+ Shto shpenzim</Link>
            <div className="user-menu">
              <NavLink to="/account" title="Llogaria">{user.email}</NavLink>
              <button className="btn small" type="button" onClick={onLogout}>Dil</button>
            </div>
          </>
        )}
      </header>
      <main>
        {flash && <div className="flash ok" role="status" key={loc.key}>{flash}</div>}
        <Outlet />
      </main>
    </>
  );
}

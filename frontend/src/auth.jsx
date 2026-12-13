import { createContext, useCallback, useContext, useEffect, useState } from "react";
import { api, onUnauthorized } from "./api.js";
import { queryClient } from "./queries.js";

const AuthContext = createContext(null);

// AuthProvider loads the server config and the logged-in user once, and
// drops the user whenever the API answers 401 (expired or revoked session).
export function AuthProvider({ children }) {
  const [state, setState] = useState({ loading: true, user: null, config: null, error: null });

  useEffect(() => {
    onUnauthorized(() => setState((s) => ({ ...s, user: null })));
    Promise.all([api.config(), api.me().catch((e) => (e.status === 401 ? null : Promise.reject(e)))])
      .then(([config, user]) => setState({ loading: false, user, config, error: null }))
      .catch((e) => setState({ loading: false, user: null, config: null, error: e.message }));
  }, []);

  const setUser = useCallback((user) => setState((s) => ({ ...s, user })), []);
  const logout = useCallback(async () => {
    try {
      await api.logout();
    } finally {
      setUser(null);
      queryClient.clear();
    }
  }, [setUser]);

  return <AuthContext.Provider value={{ ...state, setUser, logout }}>{children}</AuthContext.Provider>;
}

export const useAuth = () => useContext(AuthContext);

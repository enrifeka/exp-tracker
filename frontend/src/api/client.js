// Thin client for the Shpenzimet JSON API (/api/v1). It has no DOM or React
// dependency, so a React Native app can reuse it: create a client with a
// baseUrl and a getToken() that returns the bearer token from secure storage.

export class ApiError extends Error {
  constructor(status, body) {
    super(body?.error || `Gabim ${status}`);
    this.status = status;
    this.body = body || {};
  }
}

/**
 * @param {object} opts
 * @param {string} [opts.baseUrl]   "" for the web app (same origin), "https://…" for mobile
 * @param {() => (string|null|Promise<string|null>)} [opts.getToken]  bearer token for native clients
 * @param {() => void} [opts.onUnauthorized]  called on 401 from a private endpoint
 */
export function createClient({ baseUrl = "", getToken, onUnauthorized } = {}) {
  async function request(method, path, { query, json, form } = {}) {
    let url = `${baseUrl}/api/v1${path}`;
    if (query) {
      const q = new URLSearchParams();
      for (const [k, v] of Object.entries(query)) {
        if (v !== undefined && v !== null && v !== "" && v !== 0) q.set(k, String(v));
      }
      const s = q.toString();
      if (s) url += "?" + s;
    }
    const headers = { Accept: "application/json" };
    let body;
    if (json !== undefined) {
      headers["Content-Type"] = "application/json";
      body = JSON.stringify(json);
    } else if (form) {
      body = form; // FormData: the runtime sets the multipart boundary
    }
    const token = getToken ? await getToken() : null;
    if (token) headers.Authorization = `Bearer ${token}`;

    const res = await fetch(url, { method, headers, body, credentials: "same-origin" });
    if (res.status === 204) return null;
    let data = null;
    try {
      data = await res.json();
    } catch {
      /* empty or non-JSON body */
    }
    if (!res.ok) {
      if (res.status === 401 && onUnauthorized && !path.startsWith("/login")) onUnauthorized();
      throw new ApiError(res.status, data);
    }
    return data;
  }

  const get = (p, query) => request("GET", p, { query });

  return {
    // auth
    config: () => get("/config"),
    me: () => get("/me"),
    login: (email, password, issueToken = false) => request("POST", "/login", { json: { email, password, issueToken } }),
    register: (email, password, confirm, issueToken = false) =>
      request("POST", "/register", { json: { email, password, confirm, issueToken } }),
    logout: () => request("POST", "/logout"),
    changePassword: (current, password, confirm) =>
      request("POST", "/account/password", { json: { current, password, confirm } }),
    resetInfo: (token) => get("/reset", { token }),
    resetPassword: (token, password, confirm) => request("POST", "/reset", { json: { token, password, confirm } }),

    // data; filter = { q, category, currency, from, to }
    dashboard: (filter, by) => get("/dashboard", { ...filter, by }),
    expenses: (filter, page = 1, pageSize) => get("/expenses", { ...filter, page, pageSize }),
    expense: (id) => get(`/expenses/${id}`),
    createExpense: (e) => request("POST", "/expenses", { json: e }),
    updateExpense: (id, e) => request("PUT", `/expenses/${id}`, { json: e }),
    deleteExpense: (id) => request("DELETE", `/expenses/${id}`),

    categories: () => get("/categories"),
    createCategory: (name) => request("POST", "/categories", { json: { name } }),
    renameCategory: (id, name) => request("PUT", `/categories/${id}`, { json: { name } }),
    deleteCategory: (id) => request("DELETE", `/categories/${id}`),

    currencies: () => get("/currencies"),
    saveCurrency: (c) => request("PUT", "/currencies", { json: c }),
    deleteCurrency: (code) => request("DELETE", `/currencies/${encodeURIComponent(code)}`),

    /** @param {Blob} file  @param {boolean} dry  only check, don't import */
    importCsv: (file, dry, fileName = "import.csv") => {
      const form = new FormData();
      form.append("file", file, file.name || fileName);
      if (dry) form.append("dry", "1");
      return request("POST", "/import", { form });
    },
  };
}

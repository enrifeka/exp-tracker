// The web app's API client: same origin, session in an HttpOnly cookie.
import { createClient } from "./api/client.js";

let unauthorized = () => {};
export const onUnauthorized = (fn) => (unauthorized = fn);

export const api = createClient({ onUnauthorized: () => unauthorized() });
export { ApiError } from "./api/client.js";

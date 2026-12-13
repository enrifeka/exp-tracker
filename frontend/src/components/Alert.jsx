/** Error box for an ApiError, a string, or nothing. */
export default function Alert({ error }) {
  if (!error) return null;
  const msg = typeof error === "string" ? error : error.message;
  return <div className="flash err" role="alert">{msg}</div>;
}

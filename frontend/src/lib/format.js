// Formatting shared by every screen; pure functions, safe to reuse on mobile.
// Amounts are integer cents. Style matches the server: "1 234,50 EUR".

export const BASE_CURRENCY = "ALL";

export function formatNumber(cents) {
  const neg = cents < 0;
  const abs = Math.abs(cents);
  const units = Math.floor(abs / 100);
  const frac = abs % 100;
  const digits = String(units).replace(/\B(?=(\d{3})+(?!\d))/g, " ");
  return (neg ? "-" : "") + digits + (frac ? "," + String(frac).padStart(2, "0") : "");
}

export function formatAmount(cents, code = BASE_CURRENCY) {
  return code ? `${formatNumber(cents)} ${code}` : formatNumber(cents);
}

export const formatAll = (cents) => formatAmount(cents, BASE_CURRENCY);

export function formatPercent(share) {
  return (share * 100).toFixed(1).replace(".", ",") + "%";
}

/** Value for an amount <input>: "1234.5" style, no grouping. */
export function inputValue(cents) {
  return cents % 100 === 0 ? String(cents / 100) : (cents / 100).toFixed(2);
}

export const MONTHS = ["Jan", "Shk", "Mar", "Pri", "Maj", "Qer", "Kor", "Gus", "Sht", "Tet", "Nën", "Dhj"];

/** Chart label for a period bucket: "2024", "2024-03", "2024-03-31". */
export function periodLabel(label, by) {
  const p = label.split("-");
  if (by === "year") return p[0];
  if (by === "month") return `${MONTHS[+p[1] - 1]} ${p[0]}`;
  return `${+p[2]} ${MONTHS[+p[1] - 1]} ${p[0]}`;
}

/** Date range a bucket covers, clipped to the active filter. */
export function periodRange(label, by, filter = {}) {
  const p = label.split("-").map(Number);
  let from, to;
  if (by === "year") {
    from = `${p[0]}-01-01`;
    to = `${p[0]}-12-31`;
  } else if (by === "month") {
    const last = new Date(p[0], p[1], 0).getDate();
    from = `${label}-01`;
    to = `${label}-${String(last).padStart(2, "0")}`;
  } else {
    from = to = label;
  }
  if (filter.from && filter.from > from) from = filter.from;
  if (filter.to && filter.to < to) to = filter.to;
  return { from, to };
}

export function today() {
  const d = new Date();
  const pad = (n) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
}

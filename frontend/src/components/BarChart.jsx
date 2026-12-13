import { useEffect, useRef } from "react";
import {
  BarController, BarElement, CategoryScale, Chart, LinearScale, Tooltip,
} from "chart.js";

Chart.register(BarController, BarElement, CategoryScale, LinearScale, Tooltip);

const nf = new Intl.NumberFormat("sq-AL", { maximumFractionDigits: 0 });
const compact = (v) => {
  const a = Math.abs(v);
  if (a >= 1e6) return nf.format(v / 1e6) + " mln";
  if (a >= 1e3) return nf.format(v / 1e3) + " mijë";
  return nf.format(v);
};

function colors() {
  const css = getComputedStyle(document.documentElement);
  const t = (n) => css.getPropertyValue(n).trim();
  return {
    series: t("--series-1"), hover: t("--series-1-hover"), surface: t("--surface"),
    text: t("--text"), text2: t("--text-2"), muted: t("--muted"), grid: t("--grid"), axis: t("--axis"),
  };
}

/**
 * Single-series bar chart. values are in ALL (not cents). tooltip(i) returns
 * the tooltip line(s) for bar i; onSelect(i) runs when a bar is clicked.
 */
export default function BarChart({ labels, values, horizontal = false, tooltip, onSelect, label }) {
  const canvas = useRef(null);
  const handlers = useRef({ tooltip, onSelect });
  handlers.current = { tooltip, onSelect };

  useEffect(() => {
    const c = colors();
    Chart.defaults.font.family = 'system-ui, -apple-system, "Segoe UI", sans-serif';
    Chart.defaults.color = c.muted;
    const valueAxis = {
      beginAtZero: true,
      grid: { color: c.grid },
      border: { display: false },
      ticks: { callback: compact, maxTicksLimit: horizontal ? 5 : 6 },
    };
    const catAxis = { grid: { display: false }, border: { color: c.axis } };
    const chart = new Chart(canvas.current, {
      type: "bar",
      data: {
        labels,
        datasets: [{
          data: values,
          backgroundColor: c.series,
          hoverBackgroundColor: c.hover,
          borderRadius: horizontal ? { topRight: 4, bottomRight: 4 } : { topLeft: 4, topRight: 4 },
          borderSkipped: "start",
          maxBarThickness: horizontal ? 24 : 40,
          categoryPercentage: 0.85,
          barPercentage: 0.9,
        }],
      },
      options: {
        indexAxis: horizontal ? "y" : "x",
        maintainAspectRatio: false,
        animation: { duration: 250 },
        interaction: { mode: "index", axis: horizontal ? "y" : "x", intersect: false },
        plugins: {
          legend: { display: false },
          tooltip: {
            backgroundColor: c.surface, titleColor: c.text, bodyColor: c.text2,
            borderColor: c.axis, borderWidth: 1, padding: 10, displayColors: false,
            callbacks: { label: (ctx) => handlers.current.tooltip?.(ctx.dataIndex) ?? "" },
          },
        },
        scales: horizontal
          ? { x: valueAxis, y: { ...catAxis, ticks: { color: c.text2 } } }
          : { x: { ...catAxis, ticks: { autoSkip: true, maxRotation: 0 } }, y: valueAxis },
        onHover: (evt, els) => {
          evt.native.target.style.cursor = els.length && handlers.current.onSelect ? "pointer" : "default";
        },
        onClick: (evt, els) => {
          if (els.length) handlers.current.onSelect?.(els[0].index);
        },
      },
    });
    return () => chart.destroy();
  }, [labels, values, horizontal]);

  return <canvas ref={canvas} role="img" aria-label={label} />;
}

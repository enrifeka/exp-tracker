// Dashboard charts. Data comes from the JSON block rendered by the server.
(function () {
  const data = JSON.parse(document.getElementById("chart-data").textContent);
  const css = getComputedStyle(document.documentElement);
  const token = (name) => css.getPropertyValue(name).trim();
  const color = {
    series: token("--series-1"),
    seriesHover: token("--series-1-hover"),
    surface: token("--surface"),
    text: token("--text"),
    text2: token("--text-2"),
    muted: token("--muted"),
    grid: token("--grid"),
    axis: token("--axis"),
  };

  const months = ["Jan", "Shk", "Mar", "Pri", "Maj", "Qer", "Kor", "Gus", "Sht", "Tet", "Nën", "Dhj"];
  const nf = new Intl.NumberFormat("sq-AL", { maximumFractionDigits: 0 });
  const lek = (cents) => nf.format(Math.round(cents / 100)) + " ALL";
  const compact = (v) => {
    const a = Math.abs(v);
    if (a >= 1e6) return nf.format(v / 1e6) + " mln";
    if (a >= 1e3) return nf.format(v / 1e3) + " mijë";
    return nf.format(v);
  };

  function periodLabel(label) {
    const p = label.split("-");
    if (data.by === "year") return p[0];
    if (data.by === "month") return months[+p[1] - 1] + " " + p[0];
    return +p[2] + " " + months[+p[1] - 1] + " " + p[0];
  }

  // Date range covered by a bucket, clipped to the active filter.
  function periodRange(label) {
    const p = label.split("-").map(Number);
    let from, to;
    if (data.by === "year") {
      from = `${p[0]}-01-01`;
      to = `${p[0]}-12-31`;
    } else if (data.by === "month") {
      const last = new Date(p[0], p[1], 0).getDate();
      from = `${label}-01`;
      to = `${label}-${String(last).padStart(2, "0")}`;
    } else {
      from = to = label;
    }
    if (data.from && data.from > from) from = data.from;
    if (data.to && data.to < to) to = data.to;
    return { from, to };
  }

  function go(params) {
    const q = new URLSearchParams(data.filter);
    for (const [k, v] of Object.entries(params)) q.set(k, v);
    location.href = "/expenses?" + q.toString();
  }

  Chart.defaults.font.family = 'system-ui, -apple-system, "Segoe UI", sans-serif';
  Chart.defaults.color = color.muted;

  const tooltip = {
    backgroundColor: color.surface,
    titleColor: color.text,
    bodyColor: color.text2,
    borderColor: color.axis,
    borderWidth: 1,
    padding: 10,
    displayColors: false,
  };
  const valueAxis = {
    beginAtZero: true,
    grid: { color: color.grid },
    border: { display: false },
    ticks: { callback: compact, maxTicksLimit: 6 },
  };
  const categoryAxis = {
    grid: { display: false },
    border: { color: color.axis },
  };
  const pointer = (evt, els) => (evt.native.target.style.cursor = els.length ? "pointer" : "default");

  // Over time: one series, so no legend; the title names it.
  const periods = data.periods || [];
  new Chart(document.getElementById("chart-time"), {
    type: "bar",
    data: {
      labels: periods.map((p) => periodLabel(p.label)),
      datasets: [{
        data: periods.map((p) => p.cents / 100),
        backgroundColor: color.series,
        hoverBackgroundColor: color.seriesHover,
        borderRadius: { topLeft: 4, topRight: 4 },
        borderSkipped: "start",
        maxBarThickness: 40,
        categoryPercentage: 0.85,
        barPercentage: 0.9,
      }],
    },
    options: {
      maintainAspectRatio: false,
      interaction: { mode: "index", intersect: false },
      plugins: {
        legend: { display: false },
        tooltip: { ...tooltip, callbacks: { label: (c) => lek(periods[c.dataIndex].cents) } },
      },
      scales: { x: { ...categoryAxis, ticks: { autoSkip: true, maxRotation: 0 } }, y: valueAxis },
      onHover: pointer,
      onClick: (evt, els) => {
        if (els.length) go(periodRange(periods[els[0].index].label));
      },
    },
  });

  // By category: horizontal bars, largest first, sized to the number of rows.
  const cats = data.categories || [];
  document.getElementById("chart-cat-box").style.height = Math.max(160, cats.length * 34 + 40) + "px";
  new Chart(document.getElementById("chart-cat"), {
    type: "bar",
    data: {
      labels: cats.map((c) => c.name),
      datasets: [{
        data: cats.map((c) => c.cents / 100),
        backgroundColor: color.series,
        hoverBackgroundColor: color.seriesHover,
        borderRadius: { topRight: 4, bottomRight: 4 },
        borderSkipped: "start",
        maxBarThickness: 24,
      }],
    },
    options: {
      indexAxis: "y",
      maintainAspectRatio: false,
      interaction: { mode: "index", axis: "y", intersect: false },
      plugins: {
        legend: { display: false },
        tooltip: {
          ...tooltip,
          callbacks: {
            label: (c) => {
              const cat = cats[c.dataIndex];
              return [lek(cat.cents), `${(cat.share * 100).toFixed(1).replace(".", ",")}% · ${cat.count} shpenzime`];
            },
          },
        },
      },
      scales: {
        x: { ...valueAxis, ticks: { ...valueAxis.ticks, maxTicksLimit: 5 } },
        y: { ...categoryAxis, ticks: { color: color.text2 } },
      },
      onHover: pointer,
      onClick: (evt, els) => {
        const cat = els.length && cats[els[0].index];
        if (cat && cat.id) go({ category: cat.id });
      },
    },
  });
})();

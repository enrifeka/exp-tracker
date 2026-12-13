import { createTheme, rem } from "@mantine/core";

// One place for the look: colors, type, radius and component defaults.
export const theme = createTheme({
  primaryColor: "teal",
  primaryShade: { light: 6, dark: 5 },
  defaultRadius: "md",
  fontFamily: '"Inter Variable", Inter, system-ui, -apple-system, "Segoe UI", sans-serif',
  fontFamilyMonospace: "ui-monospace, SFMono-Regular, Menlo, monospace",
  headings: {
    fontFamily: '"Inter Variable", Inter, system-ui, sans-serif',
    fontWeight: "650",
    sizes: { h1: { fontSize: rem(26) }, h2: { fontSize: rem(19) }, h3: { fontSize: rem(16) } },
  },
  cursorType: "pointer",
  components: {
    Card: { defaultProps: { withBorder: true, radius: "lg", padding: "lg", shadow: "xs" } },
    Paper: { defaultProps: { radius: "lg" } },
    Button: { defaultProps: { radius: "md" } },
    Modal: { defaultProps: { radius: "lg", centered: true, overlayProps: { backgroundOpacity: 0.45, blur: 3 } } },
    Badge: { defaultProps: { radius: "sm", variant: "light" } },
    Tooltip: { defaultProps: { withArrow: true, openDelay: 200 } },
    NumberInput: { defaultProps: { hideControls: true } },
  },
});

// Stable color per category, so a category looks the same on every screen.
const PALETTE = ["teal", "blue", "violet", "orange", "grape", "cyan", "pink", "lime", "indigo", "yellow", "red", "green"];
export function categoryColor(key) {
  const s = String(key ?? "");
  let h = 0;
  for (let i = 0; i < s.length; i++) h = (h * 31 + s.charCodeAt(i)) >>> 0;
  return PALETTE[h % PALETTE.length];
}

// Distinct colors by rank for charts, where neighbours must differ.
export const CHART_COLORS = ["teal.6", "blue.6", "orange.6", "violet.6", "pink.6", "cyan.6", "lime.7", "indigo.6", "yellow.6", "grape.6", "red.6", "green.6"];

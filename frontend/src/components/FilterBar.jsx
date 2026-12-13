import { useEffect, useState } from "react";
import { Badge, Button, Chip, CloseButton, Collapse, Group, Paper, ScrollArea, SegmentedControl, Select, Stack, TextInput } from "@mantine/core";
import { DatePickerInput } from "@mantine/dates";
import { useDebouncedCallback, useDisclosure, useMediaQuery } from "@mantine/hooks";
import dayjs from "dayjs";
import { IconAdjustmentsHorizontal, IconCalendar, IconCategory, IconCoins, IconFilterOff, IconSearch } from "@tabler/icons-react";
import { useAuth } from "../auth.jsx";
import { useCategories, useCurrencies } from "../queries.js";

/**
 * Filters shared by the dashboard and the list: live search, category,
 * currency, a date-range picker with presets, and (dashboard) grouping.
 * Everything is written to the URL through update().
 */
export default function FilterBar({ filter, update, active, by, onByChange }) {
  const { config } = useAuth();
  const categories = useCategories();
  const currencies = useCurrencies();

  const [q, setQ] = useState(filter.q);
  useEffect(() => setQ(filter.q), [filter.q]);
  const pushQ = useDebouncedCallback((v) => update({ q: v.trim() }), 350);

  const [range, setRange] = useState([filter.from || null, filter.to || null]);
  useEffect(() => setRange([filter.from || null, filter.to || null]), [filter.from, filter.to]);

  const mobile = useMediaQuery("(max-width: 48em)");
  const [opened, { toggle }] = useDisclosure(false);
  const extra = ["category", "currency", "from"].filter((k) => filter[k]).length;
  const presets = config.presets.filter((p) => p.from);
  const activePreset = config.presets.find((p) => p.from === filter.from && p.to === filter.to)?.key ?? null;

  const controls = (
    <>
      <Select
        placeholder="Të gjitha kategoritë"
        leftSection={<IconCategory size={16} />}
        data={(categories.data ?? []).map((c) => ({ value: String(c.id), label: c.name }))}
        value={filter.category || null}
        onChange={(v) => update({ category: v })}
        searchable
        clearable
        nothingFoundMessage="Nuk u gjet"
        style={{ flex: "1 1 190px" }}
      />
      <Select
        placeholder="Çdo monedhë"
        leftSection={<IconCoins size={16} />}
        data={(currencies.data ?? []).map((c) => c.code)}
        value={filter.currency || null}
        onChange={(v) => update({ currency: v })}
        clearable
        style={{ flex: "1 1 150px" }}
      />
      <DatePickerInput
        type="range"
        placeholder="Çdo datë"
        leftSection={<IconCalendar size={16} />}
        valueFormat="D MMM YYYY"
        value={range}
        onChange={(v) => {
          setRange(v);
          if ((v[0] && v[1]) || (!v[0] && !v[1])) update({ from: v[0], to: v[1] });
        }}
        presets={presets.map((p) => ({ value: [p.from, p.to], label: p.label }))}
        allowSingleDateInRange
        clearable
        numberOfColumns={2}
        style={{ flex: "1 1 250px" }}
      />
      {by && (
        <SegmentedControl
          value={by}
          onChange={onByChange}
          data={[
            { value: "day", label: "Ditë" },
            { value: "month", label: "Muaj" },
            { value: "year", label: "Vit" },
          ]}
        />
      )}
      {active && (
        <Button
          variant="subtle"
          color="gray"
          leftSection={<IconFilterOff size={16} />}
          onClick={() => update({ q: "", category: "", currency: "", from: "", to: "" })}
        >
          Pastro
        </Button>
      )}
    </>
  );

  return (
    <Stack gap="sm" mb="lg">
      <Paper withBorder p="sm" radius="lg" shadow="xs">
        {mobile ? (
          <Stack gap="sm">
            <Group gap="sm" wrap="nowrap">
          <TextInput
            placeholder="Kërko në përshkrim ose kategori…"
            leftSection={<IconSearch size={16} />}
            value={q}
            onChange={(e) => {
              setQ(e.currentTarget.value);
              pushQ(e.currentTarget.value);
            }}
            rightSection={q ? <CloseButton size="sm" aria-label="Pastro kërkimin" onClick={() => { setQ(""); update({ q: "" }); }} /> : null}
            style={{ flex: 1 }}
          />
              <Button
                variant={extra ? "light" : "default"}
                onClick={toggle}
                leftSection={<IconAdjustmentsHorizontal size={16} />}
                rightSection={extra ? <Badge size="xs" circle>{extra}</Badge> : null}
                px="sm"
              >
                Filtra
              </Button>
            </Group>
            <Collapse in={opened}>
              <Stack gap="sm">{controls}</Stack>
            </Collapse>
          </Stack>
        ) : (
          <Group gap="sm" wrap="wrap" align="flex-end">
          <TextInput
            placeholder="Kërko në përshkrim ose kategori…"
            leftSection={<IconSearch size={16} />}
            value={q}
            onChange={(e) => {
              setQ(e.currentTarget.value);
              pushQ(e.currentTarget.value);
            }}
            rightSection={q ? <CloseButton size="sm" aria-label="Pastro kërkimin" onClick={() => { setQ(""); update({ q: "" }); }} /> : null}
            style={{ flex: "1 1 240px" }}
          />
            {controls}
          </Group>
        )}
      </Paper>
      <ScrollArea type="never">
        <Chip.Group
          value={activePreset}
          onChange={(key) => {
            const p = config.presets.find((x) => x.key === key);
            if (p) update({ from: p.from, to: p.to });
          }}
        >
          <Group gap={6} wrap="nowrap">
            {config.presets.map((p) => (
              <Chip key={p.key} value={p.key} size="xs" variant="light">
                {p.label}
              </Chip>
            ))}
          </Group>
        </Chip.Group>
      </ScrollArea>
    </Stack>
  );
}

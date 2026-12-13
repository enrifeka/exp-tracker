import { useMemo } from "react";
import { Link, useNavigate } from "react-router-dom";
import {
  Anchor, Badge, Box, Button, Card, Group, Progress, SimpleGrid, Skeleton, Stack, Table, Text, Title, UnstyledButton,
} from "@mantine/core";
import { BarChart, DonutChart } from "@mantine/charts";
import {
  IconArrowRight, IconCalendarStats, IconCash, IconChartBar, IconFileImport, IconPlus, IconReceipt, IconTrophy,
} from "@tabler/icons-react";
import FilterBar from "../components/FilterBar.jsx";
import PageHeader from "../components/PageHeader.jsx";
import StatCard from "../components/StatCard.jsx";
import EmptyState from "../components/EmptyState.jsx";
import CategoryBadge from "../components/CategoryBadge.jsx";
import { useExpenseEditor } from "../components/ExpenseEditor.jsx";
import { toQuery, useFilter } from "../hooks.js";
import { useDashboard, useExpenses } from "../queries.js";
import { CHART_COLORS } from "../theme.js";
import {
  compactAll, formatAll, formatAllRounded, formatAmount, formatInt, formatDate, formatNumber, formatPercent, periodLabel, periodRange,
} from "../lib/format.js";

const AVG_LABEL = { day: "ditë", month: "muaj", year: "vit" };
const allValue = (v) => formatNumber(Math.round(v * 100)) + " ALL";

export default function Dashboard() {
  const { filter, params, update, active } = useFilter();
  const by = params.get("by") || "month";
  const navigate = useNavigate();
  const editor = useExpenseEditor();
  const { data, isLoading, isFetching } = useDashboard(filter, by);
  const recent = useExpenses(filter, 1, 6);

  const effectiveBy = data?.by || by;
  const periods = data?.periods ?? [];
  const timeData = useMemo(
    () => periods.map((p) => ({ label: periodLabel(p.label, effectiveBy), total: p.cents / 100 })),
    [periods, effectiveBy],
  );
  const donut = useMemo(() => {
    const cats = data?.categories ?? [];
    const top = cats.slice(0, 7).map((c, i) => ({ name: c.name, value: c.cents / 100, color: CHART_COLORS[i] }));
    const rest = cats.slice(7).reduce((s, c) => s + c.cents, 0);
    if (rest > 0) top.push({ name: `${cats.length - 7} të tjera`, value: rest / 100, color: "gray.5" });
    return top;
  }, [data]);

  const listURL = (extra) => "/expenses" + toQuery(filter, extra);
  const summary = data?.summary;
  const top = data?.categories?.[0];
  const empty = data && summary.count === 0;

  return (
    <>
      <PageHeader
        title="Paneli"
        description={summary?.count ? `${formatDate(summary.first)} – ${formatDate(summary.last)}` : "Përmbledhja e shpenzimeve"}
      />
      <FilterBar filter={filter} update={update} active={active} by={effectiveBy} onByChange={(v) => update({ by: v }, { keepPage: true })} />
      {data?.note && (
        <Text size="sm" c="dimmed" mb="md">{data.note}</Text>
      )}

      {empty ? (
        <EmptyState
          icon={IconChartBar}
          title="Nuk ka shpenzime për këtë filtër"
          description="Shto shpenzimin e parë ose importo historikun nga një skedar CSV."
        >
          <Group mt="sm">
            <Button leftSection={<IconPlus size={16} />} onClick={editor.openNew}>Shto shpenzim</Button>
            <Button variant="default" leftSection={<IconFileImport size={16} />} component={Link} to="/import">Importo CSV</Button>
          </Group>
        </EmptyState>
      ) : (
        <Stack gap="lg" style={{ opacity: isFetching && !isLoading ? 0.65 : 1, transition: "opacity 150ms" }}>
          <SimpleGrid cols={{ base: 1, xs: 2, lg: 4 }} spacing="lg">
            <StatCard loading={isLoading} label="Totali" value={summary && formatInt(summary.totalCents / 100)} unit="ALL" sub="në ALL, me kursin e ditës" icon={IconCash} />
            <StatCard loading={isLoading} label={`Mesatarja / ${AVG_LABEL[effectiveBy]}`} value={data && formatInt(data.averageCents / 100)} unit="ALL" sub={`${periods.length} periudha`} icon={IconCalendarStats} color="blue" />
            <StatCard loading={isLoading} label="Shpenzime" value={summary && formatInt(summary.count)} sub={summary?.count ? `mesatarisht ${formatAllRounded(summary.totalCents / summary.count)} secili` : ""} icon={IconReceipt} color="violet" />
            <StatCard loading={isLoading} label="Kategoria kryesore" value={top?.name ?? "—"} sub={top && `${formatAllRounded(top.cents)} · ${formatPercent(top.share)}`} icon={IconTrophy} color="orange" />
          </SimpleGrid>

          <Card>
            <Group justify="space-between" mb="md">
              <div>
                <Title order={2}>Shpenzimet në kohë</Title>
                <Text size="xs" c="dimmed">Në ALL · kliko një shtyllë për të parë shpenzimet e asaj periudhe</Text>
              </div>
            </Group>
            {isLoading ? (
              <Skeleton h={320} />
            ) : (
              <BarChart
                h={320}
                data={timeData}
                dataKey="label"
                series={[{ name: "total", label: "Totali", color: "teal.6" }]}
                valueFormatter={allValue}
                yAxisProps={{ tickFormatter: compactAll, width: 84 }}
                xAxisProps={{ minTickGap: 16 }}
                gridAxis="y"
                tickLine="none"
                maxBarWidth={44}
                referenceLines={data?.averageCents ? [{ y: data.averageCents / 100, label: "Mesatarja", color: "gray.5" }] : []}
                barProps={{
                  radius: [6, 6, 0, 0],
                  onClick: (_, index) => periods[index] && navigate(listURL(periodRange(periods[index].label, effectiveBy, filter))),
                }}
              />
            )}
          </Card>

          <SimpleGrid cols={{ base: 1, md: 2 }} spacing="lg">
            <Card>
              <Title order={2} mb="md">Sipas kategorive</Title>
              {isLoading ? (
                <Skeleton h={260} />
              ) : (
                <Group align="center" gap="xl" wrap="wrap" justify="center">
                  <DonutChart
                    data={donut}
                    size={210}
                    thickness={28}
                    paddingAngle={2}
                    valueFormatter={allValue}
                    chartLabel={compactAll(summary.totalCents / 100) + " ALL"}
                    tooltipDataSource="segment"
                    pieProps={{
                      onClick: (_, index) => {
                        const c = data.categories[index];
                        if (c && index < 7) navigate(listURL({ category: c.id }));
                      },
                    }}
                  />
                  <Stack gap={6} style={{ flex: "1 1 180px" }}>
                    {donut.map((d) => (
                      <Group key={d.name} justify="space-between" gap="xs" wrap="nowrap">
                        <Group gap={8} wrap="nowrap" style={{ minWidth: 0 }}>
                          <Box w={10} h={10} style={{ borderRadius: 3, flex: "none", background: `var(--mantine-color-${d.color.replace(".", "-")})` }} />
                          <Text size="sm" truncate>{d.name}</Text>
                        </Group>
                        <Text size="sm" c="dimmed" className="num">{formatPercent(d.value / (summary.totalCents / 100))}</Text>
                      </Group>
                    ))}
                  </Stack>
                </Group>
              )}
            </Card>

            <Card>
              <Group justify="space-between" mb="md">
                <Title order={2}>Kategoritë</Title>
                <Badge variant="default">{data?.categories.length ?? 0}</Badge>
              </Group>
              {isLoading ? (
                <Skeleton h={260} />
              ) : (
                <Stack gap="sm" mah={300} style={{ overflowY: "auto" }} pr={4}>
                  {data.categories.map((c, i) => (
                    <UnstyledButton key={c.id} component={Link} to={listURL({ category: c.id })}>
                      <Group justify="space-between" gap="xs" mb={4} wrap="nowrap">
                        <Text size="sm" fw={500} truncate>{c.name}</Text>
                        <Group gap="xs" wrap="nowrap">
                          <Text size="xs" c="dimmed">{c.count}×</Text>
                          <Text size="sm" fw={600} className="num">{formatAll(c.cents)}</Text>
                        </Group>
                      </Group>
                      <Progress value={c.share * 100} color={i < 7 ? CHART_COLORS[i] : "gray.5"} size="sm" radius="xl" />
                    </UnstyledButton>
                  ))}
                </Stack>
              )}
            </Card>
          </SimpleGrid>

          <Card>
            <Group justify="space-between" mb="sm">
              <Title order={2}>Të fundit</Title>
              <Anchor component={Link} to={listURL({})} size="sm">
                <Group gap={4}>Shiko të gjitha <IconArrowRight size={14} /></Group>
              </Anchor>
            </Group>
            <Table.ScrollContainer minWidth={520}>
              <Table highlightOnHover verticalSpacing="sm">
                <Table.Tbody>
                  {(recent.data?.items ?? []).map((e) => (
                    <Table.Tr key={e.id} className="clickable-row" onClick={() => editor.openEdit(e.id)}>
                      <Table.Td w={120}><Text size="sm" c="dimmed">{formatDate(e.date)}</Text></Table.Td>
                      <Table.Td w={180}><CategoryBadge name={e.categoryName} /></Table.Td>
                      <Table.Td><Text size="sm" truncate>{e.description || <Text span c="dimmed">—</Text>}</Text></Table.Td>
                      <Table.Td ta="right"><Text size="sm" fw={600} className="num">{formatAmount(e.amountCents, e.currency)}</Text></Table.Td>
                    </Table.Tr>
                  ))}
                </Table.Tbody>
              </Table>
            </Table.ScrollContainer>
          </Card>
        </Stack>
      )}
    </>
  );
}

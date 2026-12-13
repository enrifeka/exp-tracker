import { useEffect } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import {
  ActionIcon, Button, Card, Group, Menu, Pagination, Skeleton, Stack, Table, Text, Tooltip, UnstyledButton,
} from "@mantine/core";
import { useMediaQuery } from "@mantine/hooks";
import { modals } from "@mantine/modals";
import { IconChartBar, IconDots, IconPencil, IconPlus, IconReceiptOff, IconTrash } from "@tabler/icons-react";
import { api } from "../api.js";
import CategoryBadge from "../components/CategoryBadge.jsx";
import EmptyState from "../components/EmptyState.jsx";
import FilterBar from "../components/FilterBar.jsx";
import PageHeader from "../components/PageHeader.jsx";
import { useExpenseEditor } from "../components/ExpenseEditor.jsx";
import { toQuery, useFilter } from "../hooks.js";
import { formatAll, formatAmount, formatDate, formatInt } from "../lib/format.js";
import { notifyError, notifyOk } from "../notify.js";
import { refreshData, useExpenses } from "../queries.js";

export default function Expenses({ openNew }) {
  const { filter, params, update, active } = useFilter();
  const page = Math.max(1, parseInt(params.get("page"), 10) || 1);
  const { data, isLoading, isFetching } = useExpenses(filter, page);
  const editor = useExpenseEditor();
  const navigate = useNavigate();
  const { id } = useParams();
  const mobile = useMediaQuery("(max-width: 48em)");

  // Old links (/expenses/new, /expenses/12/edit) open the modal.
  useEffect(() => {
    if (openNew) editor.openNew();
    else if (id) editor.openEdit(Number(id));
    if (openNew || id) navigate("/expenses" + toQuery(filter), { replace: true });
  }, [openNew, id]); // eslint-disable-line react-hooks/exhaustive-deps

  function confirmDelete(e) {
    modals.openConfirmModal({
      title: "Ta fshij këtë shpenzim?",
      children: (
        <Text size="sm">
          {formatAmount(e.amountCents, e.currency)} · {e.categoryName} · {formatDate(e.date)}
          {e.description && ` · ${e.description}`}
        </Text>
      ),
      labels: { confirm: "Fshi", cancel: "Anulo" },
      confirmProps: { color: "red" },
      onConfirm: async () => {
        try {
          await api.deleteExpense(e.id);
          await refreshData();
          notifyOk("Shpenzimi u fshi");
        } catch (err) {
          notifyError(err);
        }
      },
    });
  }

  const summary = data?.summary;
  return (
    <>
      <PageHeader
        title="Shpenzimet"
        description={
          summary
            ? `${formatInt(summary.count)} shpenzime${active ? " që përputhen" : ""} · ${formatAll(summary.totalCents)}`
            : " "
        }
      >
        {summary?.count > 0 && (
          <Button variant="default" leftSection={<IconChartBar size={16} />} component={Link} to={"/" + toQuery(filter)}>
            Grafikët
          </Button>
        )}
        <Button leftSection={<IconPlus size={16} />} onClick={editor.openNew}>Shto</Button>
      </PageHeader>

      <FilterBar filter={filter} update={update} active={active} />

      {isLoading ? (
        <Stack gap="xs">{Array.from({ length: 8 }, (_, i) => <Skeleton key={i} h={44} />)}</Stack>
      ) : data.items.length === 0 ? (
        <EmptyState
          icon={IconReceiptOff}
          title="Nuk u gjet asnjë shpenzim"
          description={active ? "Provo të ndryshosh ose të pastrosh filtrat." : "Shto shpenzimin e parë."}
        />
      ) : (
        <Card p={0} style={{ opacity: isFetching ? 0.65 : 1, transition: "opacity 150ms" }}>
          {mobile ? (
            <Stack gap={0}>
              {data.items.map((e) => (
                <UnstyledButton
                  key={e.id}
                  onClick={() => editor.openEdit(e.id)}
                  px="md"
                  py="sm"
                  style={{ borderBottom: "1px solid var(--mantine-color-default-border)" }}
                >
                  <Group justify="space-between" wrap="nowrap" align="flex-start">
                    <Stack gap={4} style={{ minWidth: 0 }}>
                      <Group gap={6} wrap="nowrap">
                        <CategoryBadge name={e.categoryName} size="sm" />
                        <Text size="xs" c="dimmed">{formatDate(e.date)}</Text>
                      </Group>
                      {e.description && <Text size="sm" truncate>{e.description}</Text>}
                    </Stack>
                    <Stack gap={0} align="flex-end">
                      <Text size="sm" fw={650} className="num">{formatAmount(e.amountCents, e.currency)}</Text>
                      {e.currency !== "ALL" && <Text size="xs" c="dimmed" className="num">{formatAll(e.allCents)}</Text>}
                    </Stack>
                  </Group>
                </UnstyledButton>
              ))}
            </Stack>
          ) : (
          <Table.ScrollContainer minWidth={720}>
            <Table highlightOnHover verticalSpacing="sm" horizontalSpacing="md" stickyHeader>
              <Table.Thead>
                <Table.Tr>
                  <Table.Th w={130}>Data</Table.Th>
                  <Table.Th w={200}>Kategoria</Table.Th>
                  <Table.Th>Përshkrimi</Table.Th>
                  <Table.Th ta="right" w={150}>Shuma</Table.Th>
                  <Table.Th ta="right" w={140}>Në ALL</Table.Th>
                  <Table.Th w={52} />
                </Table.Tr>
              </Table.Thead>
              <Table.Tbody>
                {data.items.map((e) => (
                  <Table.Tr key={e.id} className="clickable-row" onClick={() => editor.openEdit(e.id)}>
                    <Table.Td><Text size="sm" c="dimmed" className="num">{formatDate(e.date)}</Text></Table.Td>
                    <Table.Td><CategoryBadge name={e.categoryName} /></Table.Td>
                    <Table.Td><Text size="sm" lineClamp={1}>{e.description}</Text></Table.Td>
                    <Table.Td ta="right"><Text size="sm" fw={600} className="num">{formatAmount(e.amountCents, e.currency)}</Text></Table.Td>
                    <Table.Td ta="right">
                      {e.currency !== "ALL" && (
                        <Tooltip label={`Kursi: 1 ${e.currency} = ${String(e.rateToAll).replace(".", ",")} ALL`}>
                          <Text size="sm" c="dimmed" className="num" span>{formatAll(e.allCents)}</Text>
                        </Tooltip>
                      )}
                    </Table.Td>
                    <Table.Td onClick={(ev) => ev.stopPropagation()}>
                      <Menu position="bottom-end" withinPortal>
                        <Menu.Target>
                          <ActionIcon variant="subtle" color="gray" aria-label="Veprime"><IconDots size={16} /></ActionIcon>
                        </Menu.Target>
                        <Menu.Dropdown>
                          <Menu.Item leftSection={<IconPencil size={15} />} onClick={() => editor.openEdit(e.id)}>Ndrysho</Menu.Item>
                          <Menu.Item color="red" leftSection={<IconTrash size={15} />} onClick={() => confirmDelete(e)}>Fshi</Menu.Item>
                        </Menu.Dropdown>
                      </Menu>
                    </Table.Td>
                  </Table.Tr>
                ))}
              </Table.Tbody>
            </Table>
          </Table.ScrollContainer>
          )}
          {data.pages > 1 && (
            <Group justify="space-between" p="md" style={{ borderTop: "1px solid var(--mantine-color-default-border)" }}>
              <Text size="sm" c="dimmed" visibleFrom="xs">
                Faqja {page} nga {data.pages}
              </Text>
              <Pagination
                total={data.pages}
                value={page}
                onChange={(p) => {
                  update({ page: p > 1 ? p : "" }, { keepPage: true });
                  window.scrollTo({ top: 0, behavior: "smooth" });
                }}
                size="sm"
                radius="md"
                siblings={mobile ? 0 : 1}
                boundaries={1}
              />
            </Group>
          )}
        </Card>
      )}
    </>
  );
}

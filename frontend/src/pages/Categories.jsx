import { useState } from "react";
import { Link } from "react-router-dom";
import {
  ActionIcon, Anchor, Button, Card, Group, Progress, Skeleton, Stack, Table, Text, TextInput, Tooltip,
} from "@mantine/core";
import { modals } from "@mantine/modals";
import { IconCategory, IconCheck, IconPencil, IconPlus, IconSearch, IconTrash, IconX } from "@tabler/icons-react";
import { api } from "../api.js";
import EmptyState from "../components/EmptyState.jsx";
import PageHeader from "../components/PageHeader.jsx";
import { formatAll } from "../lib/format.js";
import { notifyError, notifyOk } from "../notify.js";
import { refreshData, useCategories } from "../queries.js";
import { categoryColor } from "../theme.js";

function NameCell({ cat }) {
  const [editing, setEditing] = useState(false);
  const [name, setName] = useState(cat.name);
  const [busy, setBusy] = useState(false);

  async function save() {
    if (name.trim() === cat.name) return setEditing(false);
    setBusy(true);
    try {
      await api.renameCategory(cat.id, name);
      await refreshData();
      notifyOk(`“${cat.name}” → “${name.trim()}”`, "Kategoria u riemërtua");
      setEditing(false);
    } catch (err) {
      notifyError(err);
    } finally {
      setBusy(false);
    }
  }

  if (!editing) {
    return (
      <Group gap="xs" wrap="nowrap">
        <span style={{ width: 10, height: 10, borderRadius: 3, flex: "none", background: `var(--mantine-color-${categoryColor(cat.name)}-6)` }} />
        <Text fw={500} size="sm">{cat.name}</Text>
        <Tooltip label="Riemërto">
          <ActionIcon variant="subtle" color="gray" size="sm" onClick={() => setEditing(true)} aria-label="Riemërto">
            <IconPencil size={14} />
          </ActionIcon>
        </Tooltip>
      </Group>
    );
  }
  return (
    <form
      onSubmit={(e) => {
        e.preventDefault();
        save();
      }}
    >
      <Group gap={6} wrap="nowrap">
        <TextInput
          size="xs"
          value={name}
          onChange={(e) => setName(e.currentTarget.value)}
          onKeyDown={(e) => e.key === "Escape" && (setName(cat.name), setEditing(false))}
          autoFocus
          required
          aria-label="Emri i kategorisë"
        />
        <ActionIcon type="submit" size="md" loading={busy} aria-label="Ruaj"><IconCheck size={15} /></ActionIcon>
        <ActionIcon variant="default" size="md" onClick={() => (setName(cat.name), setEditing(false))} aria-label="Anulo">
          <IconX size={15} />
        </ActionIcon>
      </Group>
    </form>
  );
}

export default function Categories() {
  const { data, isLoading } = useCategories();
  const [name, setName] = useState("");
  const [search, setSearch] = useState("");
  const [busy, setBusy] = useState(false);

  async function create(e) {
    e.preventDefault();
    setBusy(true);
    try {
      await api.createCategory(name);
      await refreshData();
      notifyOk(`“${name.trim()}”`, "Kategoria u shtua");
      setName("");
    } catch (err) {
      notifyError(err);
    } finally {
      setBusy(false);
    }
  }

  function confirmDelete(cat) {
    modals.openConfirmModal({
      title: `Ta fshij kategorinë “${cat.name}”?`,
      children: <Text size="sm">Kategoria nuk ka shpenzime, kështu që fshirja s'prek asgjë tjetër.</Text>,
      labels: { confirm: "Fshi", cancel: "Anulo" },
      confirmProps: { color: "red" },
      onConfirm: async () => {
        try {
          await api.deleteCategory(cat.id);
          await refreshData();
          notifyOk("Kategoria u fshi");
        } catch (err) {
          notifyError(err);
        }
      },
    });
  }

  const total = (data ?? []).reduce((s, c) => s + c.totalCents, 0);
  const shown = (data ?? [])
    .filter((c) => c.name.toLowerCase().includes(search.trim().toLowerCase()))
    .sort((a, b) => b.totalCents - a.totalCents || a.name.localeCompare(b.name));

  return (
    <>
      <PageHeader title="Kategoritë" description={data ? `${data.length} kategori` : " "} />

      <Card mb="lg">
        <form onSubmit={create}>
          <Group align="flex-end" gap="sm">
            <TextInput
              label="Kategori e re"
              placeholder="p.sh. Kafe"
              value={name}
              onChange={(e) => setName(e.currentTarget.value)}
              required
              style={{ flex: "1 1 260px" }}
            />
            <Button type="submit" leftSection={<IconPlus size={16} />} loading={busy}>Shto</Button>
          </Group>
        </form>
      </Card>

      {isLoading ? (
        <Stack gap="xs">{Array.from({ length: 6 }, (_, i) => <Skeleton key={i} h={44} />)}</Stack>
      ) : data.length === 0 ? (
        <EmptyState icon={IconCategory} title="Nuk ke ende kategori" description="Shto një më sipër, ose importo një CSV dhe kategoritë krijohen vetë." />
      ) : (
        <Card p={0}>
          <Group p="md" pb="xs">
            <TextInput
              placeholder="Kërko kategori…"
              leftSection={<IconSearch size={16} />}
              value={search}
              onChange={(e) => setSearch(e.currentTarget.value)}
              w={280}
            />
          </Group>
          <Table.ScrollContainer minWidth={640}>
            <Table highlightOnHover verticalSpacing="sm" horizontalSpacing="md">
              <Table.Thead>
                <Table.Tr>
                  <Table.Th>Emri</Table.Th>
                  <Table.Th ta="right" w={110}>Shpenzime</Table.Th>
                  <Table.Th ta="right" w={150}>Totali</Table.Th>
                  <Table.Th w={180}>Pjesa</Table.Th>
                  <Table.Th w={52} />
                </Table.Tr>
              </Table.Thead>
              <Table.Tbody>
                {shown.map((c) => (
                  <Table.Tr key={c.id}>
                    <Table.Td><NameCell key={c.name} cat={c} /></Table.Td>
                    <Table.Td ta="right">
                      <Anchor component={Link} to={`/expenses?category=${c.id}`} size="sm" className="num">{c.count}</Anchor>
                    </Table.Td>
                    <Table.Td ta="right"><Text size="sm" fw={600} className="num">{formatAll(c.totalCents)}</Text></Table.Td>
                    <Table.Td>
                      <Progress value={total ? (c.totalCents / total) * 100 : 0} color={categoryColor(c.name)} size="sm" radius="xl" />
                    </Table.Td>
                    <Table.Td>
                      <Tooltip label={c.count ? "Ka shpenzime të lidhura, s'mund të fshihet" : "Fshi"}>
                        <ActionIcon variant="subtle" color="red" disabled={c.count > 0} onClick={() => confirmDelete(c)} aria-label="Fshi">
                          <IconTrash size={16} />
                        </ActionIcon>
                      </Tooltip>
                    </Table.Td>
                  </Table.Tr>
                ))}
              </Table.Tbody>
            </Table>
          </Table.ScrollContainer>
        </Card>
      )}
    </>
  );
}

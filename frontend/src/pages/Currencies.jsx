import { useState } from "react";
import { Link } from "react-router-dom";
import {
  ActionIcon, Alert, Anchor, Badge, Button, Card, Group, Modal, NumberInput, SimpleGrid, Skeleton, Stack, Table, Text, TextInput, Tooltip,
} from "@mantine/core";
import { useDisclosure } from "@mantine/hooks";
import { modals } from "@mantine/modals";
import { IconDeviceFloppy, IconInfoCircle, IconPlus, IconTrash } from "@tabler/icons-react";
import { api } from "../api.js";
import PageHeader from "../components/PageHeader.jsx";
import { formatInt } from "../lib/format.js";
import { notifyError, notifyOk } from "../notify.js";
import { refreshData, useCurrencies } from "../queries.js";

const rateProps = { decimalSeparator: ",", thousandSeparator: " ", decimalScale: 6, min: 0, allowNegative: false };

function CurrencyRow({ cur }) {
  const [f, setF] = useState({ name: cur.name, symbol: cur.symbol, rateToAll: cur.rateToAll });
  const [busy, setBusy] = useState(false);
  const dirty = f.name !== cur.name || f.symbol !== cur.symbol || Number(f.rateToAll) !== cur.rateToAll;

  async function save() {
    setBusy(true);
    try {
      await api.saveCurrency({ code: cur.code, name: f.name, symbol: f.symbol, rateToAll: Number(f.rateToAll) });
      await refreshData();
      notifyOk(cur.code, "Monedha u ruajt");
    } catch (err) {
      notifyError(err);
    } finally {
      setBusy(false);
    }
  }

  function confirmDelete() {
    modals.openConfirmModal({
      title: `Ta fshij monedhën ${cur.code}?`,
      children: <Text size="sm">Monedhat janë të përbashkëta për të gjitha llogaritë.</Text>,
      labels: { confirm: "Fshi", cancel: "Anulo" },
      confirmProps: { color: "red" },
      onConfirm: async () => {
        try {
          await api.deleteCurrency(cur.code);
          await refreshData();
          notifyOk(cur.code, "Monedha u fshi");
        } catch (err) {
          notifyError(err);
        }
      },
    });
  }

  return (
    <Table.Tr>
      <Table.Td>
        <Group gap="xs" wrap="nowrap">
          <Text fw={700} ff="monospace">{cur.code}</Text>
          {cur.isBase && <Badge size="xs" color="teal">bazë</Badge>}
        </Group>
      </Table.Td>
      <Table.Td><TextInput size="xs" value={f.name} onChange={(e) => setF({ ...f, name: e.currentTarget.value })} aria-label="Emri" /></Table.Td>
      <Table.Td><TextInput size="xs" w={70} value={f.symbol} onChange={(e) => setF({ ...f, symbol: e.currentTarget.value })} aria-label="Simboli" /></Table.Td>
      <Table.Td>
        <NumberInput
          size="xs"
          w={130}
          {...rateProps}
          value={f.rateToAll}
          onChange={(v) => setF({ ...f, rateToAll: v })}
          disabled={cur.isBase}
          rightSection={<Text size="xs" c="dimmed">ALL</Text>}
          rightSectionWidth={40}
          aria-label="Kursi"
        />
      </Table.Td>
      <Table.Td ta="right">
        <Anchor component={Link} to={`/expenses?currency=${cur.code}`} size="sm" className="num">{formatInt(cur.inUse)}</Anchor>
      </Table.Td>
      <Table.Td>
        <Group gap={4} justify="flex-end" wrap="nowrap">
          <Button size="xs" variant={dirty ? "filled" : "default"} disabled={!dirty} loading={busy} onClick={save} leftSection={<IconDeviceFloppy size={14} />}>
            Ruaj
          </Button>
          <Tooltip label={cur.isBase ? "Monedha bazë s'fshihet" : cur.inUse ? "Përdoret nga shpenzime" : "Fshi"}>
            <ActionIcon variant="subtle" color="red" disabled={cur.isBase || cur.inUse > 0} onClick={confirmDelete} aria-label="Fshi">
              <IconTrash size={16} />
            </ActionIcon>
          </Tooltip>
        </Group>
      </Table.Td>
    </Table.Tr>
  );
}

function AddCurrency({ onDone }) {
  const [f, setF] = useState({ code: "", name: "", symbol: "", rateToAll: "" });
  const [busy, setBusy] = useState(false);
  async function submit(e) {
    e.preventDefault();
    setBusy(true);
    try {
      const c = await api.saveCurrency({ ...f, rateToAll: Number(f.rateToAll) });
      await refreshData();
      notifyOk(c.code, "Monedha u shtua");
      onDone();
    } catch (err) {
      notifyError(err);
    } finally {
      setBusy(false);
    }
  }
  return (
    <form onSubmit={submit}>
      <Stack>
        <SimpleGrid cols={2}>
          <TextInput label="Kodi" placeholder="CHF" maxLength={3} required value={f.code}
            onChange={(e) => setF({ ...f, code: e.currentTarget.value.toUpperCase() })} data-autofocus />
          <TextInput label="Simboli" placeholder="Fr" value={f.symbol} onChange={(e) => setF({ ...f, symbol: e.currentTarget.value })} />
        </SimpleGrid>
        <TextInput label="Emri" placeholder="Frank zviceran" value={f.name} onChange={(e) => setF({ ...f, name: e.currentTarget.value })} />
        <NumberInput label="1 njësi = ? ALL" placeholder="105" required {...rateProps} value={f.rateToAll} onChange={(v) => setF({ ...f, rateToAll: v })} />
        <Group justify="flex-end">
          <Button type="submit" loading={busy}>Shto monedhën</Button>
        </Group>
      </Stack>
    </form>
  );
}

export default function Currencies() {
  const { data, isLoading } = useCurrencies();
  const [opened, { open, close }] = useDisclosure(false);

  return (
    <>
      <PageHeader title="Monedhat" description="Kursi tregon sa Lek vlen 1 njësi e monedhës.">
        <Button leftSection={<IconPlus size={16} />} onClick={open}>Shto monedhë</Button>
      </PageHeader>

      <Alert variant="light" color="blue" icon={<IconInfoCircle size={18} />} mb="lg" radius="lg">
        ALL është monedha bazë. Çdo shpenzim ruan kursin e ditës kur u regjistrua, kështu që ndryshimi i kursit këtu prek vetëm
        shpenzimet e reja. Monedhat janë të përbashkëta për të gjitha llogaritë.
      </Alert>

      {isLoading ? (
        <Skeleton h={220} />
      ) : (
        <Card p={0}>
          <Table.ScrollContainer minWidth={760}>
            <Table verticalSpacing="sm" horizontalSpacing="md">
              <Table.Thead>
                <Table.Tr>
                  <Table.Th w={130}>Kodi</Table.Th>
                  <Table.Th>Emri</Table.Th>
                  <Table.Th w={90}>Simboli</Table.Th>
                  <Table.Th w={150}>Kursi</Table.Th>
                  <Table.Th ta="right" w={110}>Përdorime</Table.Th>
                  <Table.Th w={150} />
                </Table.Tr>
              </Table.Thead>
              <Table.Tbody>
                {data.map((c) => <CurrencyRow key={`${c.code}:${c.rateToAll}:${c.name}:${c.symbol}`} cur={c} />)}
              </Table.Tbody>
            </Table>
          </Table.ScrollContainer>
        </Card>
      )}

      <Modal opened={opened} onClose={close} title={<Text fw={650} size="lg">Shto monedhë</Text>}>
        <AddCurrency onDone={close} />
      </Modal>
    </>
  );
}

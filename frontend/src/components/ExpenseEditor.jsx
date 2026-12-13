import { createContext, useCallback, useContext, useEffect, useRef, useState } from "react";
import {
  Alert, Button, Group, Modal, NumberInput, Select, SimpleGrid, Stack, Text, TextInput,
} from "@mantine/core";
import { DatePickerInput } from "@mantine/dates";
import { useLocalStorage } from "@mantine/hooks";
import { modals } from "@mantine/modals";
import { IconAlertCircle, IconCalendar, IconPlus, IconTrash } from "@tabler/icons-react";
import dayjs from "dayjs";
import { api } from "../api.js";
import { notifyError, notifyOk } from "../notify.js";
import { refreshData, useCategories, useCurrencies, useExpense } from "../queries.js";
import { formatAmount, today } from "../lib/format.js";

const EditorContext = createContext(null);

/** Opens the add/edit expense modal from anywhere: openNew(defaults), openEdit(id). */
export const useExpenseEditor = () => useContext(EditorContext);

export function ExpenseEditorProvider({ children }) {
  const [state, setState] = useState({ opened: false, id: null, key: 0 });
  const openNew = useCallback(() => setState((s) => ({ opened: true, id: null, key: s.key + 1 })), []);
  const openEdit = useCallback((id) => setState((s) => ({ opened: true, id, key: s.key + 1 })), []);
  const close = useCallback(() => setState((s) => ({ ...s, opened: false })), []);

  return (
    <EditorContext.Provider value={{ openNew, openEdit }}>
      {children}
      <Modal
        opened={state.opened}
        onClose={close}
        title={<Text fw={650} size="lg">{state.id ? "Ndrysho shpenzimin" : "Shto shpenzim"}</Text>}
        size="lg"
      >
        <ExpenseForm key={state.key} id={state.id} onDone={close} />
      </Modal>
    </EditorContext.Provider>
  );
}

const DATE_PRESETS = () => [
  { value: today(), label: "Sot" },
  { value: dayjs().subtract(1, "day").format("YYYY-MM-DD"), label: "Dje" },
  { value: dayjs().subtract(2, "day").format("YYYY-MM-DD"), label: "Pardje" },
];

function ExpenseForm({ id, onDone }) {
  const editing = Boolean(id);
  const categories = useCategories();
  const currencies = useCurrencies();
  const existing = useExpense(id);
  // Last choices, so entering several receipts in a row is quick.
  const [last, setLast] = useLocalStorage({ key: "shpenzimet:last-expense", defaultValue: { currency: "ALL", categoryId: "" } });

  const [form, setForm] = useState(() => ({
    amount: "", currency: last.currency || "ALL", categoryId: last.categoryId || null, date: last.date || today(), description: "",
  }));
  const [error, setError] = useState(null);
  const [busy, setBusy] = useState(false);
  const [catSearch, setCatSearch] = useState("");
  const amountRef = useRef(null);

  useEffect(() => {
    const e = existing.data;
    if (e) {
      setForm({ amount: e.amountCents / 100, currency: e.currency, categoryId: String(e.categoryId), date: e.date, description: e.description });
    }
  }, [existing.data]);

  const set = (k) => (v) => setForm((f) => ({ ...f, [k]: v?.currentTarget ? v.currentTarget.value : v }));

  async function createCategory(name) {
    try {
      const c = await api.createCategory(name);
      await refreshData();
      setForm((f) => ({ ...f, categoryId: String(c.id) }));
      setCatSearch("");
      notifyOk(`Kategoria “${c.name}” u krijua`);
    } catch (err) {
      notifyError(err);
    }
  }

  async function save(keepOpen) {
    setError(null);
    const amount = typeof form.amount === "number" ? form.amount : Number(String(form.amount).replace(",", "."));
    if (!amount || amount <= 0) return setError("Shuma duhet të jetë më e madhe se 0");
    if (!form.categoryId) return setError("Zgjidh një kategori");
    setBusy(true);
    const body = {
      amountCents: Math.round(amount * 100),
      currency: form.currency,
      categoryId: Number(form.categoryId),
      date: form.date,
      description: form.description,
    };
    try {
      const saved = editing ? await api.updateExpense(id, body) : await api.createExpense(body);
      await refreshData();
      if (editing) {
        notifyOk("Shpenzimi u ndryshua");
        onDone();
        return;
      }
      setLast({ currency: saved.currency, categoryId: String(saved.categoryId), date: saved.date });
      notifyOk(formatAmount(saved.amountCents, saved.currency) + (saved.description ? ` · ${saved.description}` : ""), "U shtua");
      if (keepOpen) {
        setForm((f) => ({ ...f, amount: "", description: "" }));
        amountRef.current?.focus();
      } else {
        onDone();
      }
    } catch (err) {
      setError(err.message);
    } finally {
      setBusy(false);
    }
  }

  function confirmDelete() {
    modals.openConfirmModal({
      title: "Ta fshij këtë shpenzim?",
      children: <Text size="sm">Ky veprim nuk kthehet mbrapsht.</Text>,
      labels: { confirm: "Fshi", cancel: "Anulo" },
      confirmProps: { color: "red" },
      onConfirm: async () => {
        try {
          await api.deleteExpense(id);
          await refreshData();
          notifyOk("Shpenzimi u fshi");
          onDone();
        } catch (err) {
          notifyError(err);
        }
      },
    });
  }

  if (editing && existing.error) {
    return <Alert color="red" icon={<IconAlertCircle />}>{existing.error.message}</Alert>;
  }

  const catData = (categories.data ?? []).map((c) => ({ value: String(c.id), label: c.name }));
  const curData = (currencies.data ?? []).map((c) => ({ value: c.code, label: c.symbol ? `${c.code} · ${c.symbol}` : c.code }));
  const typed = catSearch.trim();
  const canCreate = typed && !catData.some((c) => c.label.toLowerCase() === typed.toLowerCase());

  return (
    <form
      onSubmit={(e) => {
        e.preventDefault();
        save(false);
      }}
    >
      <Stack gap="md">
        {error && <Alert color="red" variant="light" icon={<IconAlertCircle size={18} />}>{error}</Alert>}
        <SimpleGrid cols={{ base: 1, xs: 3 }} spacing="md">
          <NumberInput
            ref={amountRef}
            label="Shuma"
            placeholder="0,00"
            value={form.amount}
            onChange={set("amount")}
            decimalSeparator=","
            thousandSeparator=" "
            decimalScale={2}
            min={0}
            allowNegative={false}
            data-autofocus
            size="md"
            styles={{ input: { fontWeight: 600, fontSize: "var(--mantine-font-size-lg)" } }}
            style={{ gridColumn: "span 2" }}
            required
          />
          <Select label="Monedha" data={curData} value={form.currency} onChange={set("currency")} allowDeselect={false} size="md" />
        </SimpleGrid>

        <Select
          label="Kategoria"
          placeholder="Zgjidh ose shkruaj për të krijuar"
          data={catData}
          value={form.categoryId}
          onChange={set("categoryId")}
          searchable
          searchValue={catSearch}
          onSearchChange={setCatSearch}
          nothingFoundMessage={
            canCreate ? (
              <Button
                variant="light"
                size="xs"
                fullWidth
                leftSection={<IconPlus size={14} />}
                onMouseDown={(e) => e.preventDefault()}
                onClick={() => createCategory(typed)}
              >
                Krijo kategorinë “{typed}”
              </Button>
            ) : (
              "Nuk u gjet"
            )
          }
          maxDropdownHeight={280}
          required
        />

        <SimpleGrid cols={{ base: 1, xs: 2 }} spacing="md">
          <DatePickerInput
            label="Data"
            value={form.date}
            onChange={set("date")}
            valueFormat="D MMMM YYYY"
            leftSection={<IconCalendar size={16} />}
            presets={DATE_PRESETS()}
            maxDate={dayjs().add(1, "year").format("YYYY-MM-DD")}
            required
          />
          <TextInput label="Përshkrimi" placeholder="opsionale" value={form.description} onChange={set("description")} />
        </SimpleGrid>

        <Group justify="space-between" mt="sm">
          {editing ? (
            <Button variant="subtle" color="red" leftSection={<IconTrash size={16} />} onClick={confirmDelete}>
              Fshi
            </Button>
          ) : (
            <Text size="xs" c="dimmed">Kursi i monedhës ruhet bashkë me shpenzimin.</Text>
          )}
          <Group gap="sm">
            {!editing && (
              <Button variant="default" onClick={() => save(true)} loading={busy}>
                Shto & vazhdo
              </Button>
            )}
            <Button type="submit" loading={busy} disabled={editing && existing.isLoading}>
              {editing ? "Ruaj ndryshimet" : "Shto"}
            </Button>
          </Group>
        </Group>
      </Stack>
    </form>
  );
}

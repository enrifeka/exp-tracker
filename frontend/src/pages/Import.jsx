import { useState } from "react";
import { useNavigate } from "react-router-dom";
import {
  Accordion, Alert, Badge, Button, Card, Code, Group, List, ScrollArea, SimpleGrid, Stack, Stepper, Table, Text, ThemeIcon,
} from "@mantine/core";
import { Dropzone } from "@mantine/dropzone";
import {
  IconAlertTriangle, IconCheck, IconFileSpreadsheet, IconFileUpload, IconInfoCircle, IconUpload, IconX,
} from "@tabler/icons-react";
import { api } from "../api.js";
import PageHeader from "../components/PageHeader.jsx";
import CategoryBadge from "../components/CategoryBadge.jsx";
import { formatAmount, formatDate, formatInt } from "../lib/format.js";
import { notifyOk } from "../notify.js";
import { refreshData } from "../queries.js";

function RowsTable({ rows }) {
  return (
    <Table.ScrollContainer minWidth={600}>
      <Table verticalSpacing="xs" striped>
        <Table.Thead>
          <Table.Tr>
            <Table.Th w={70}>Rreshti</Table.Th><Table.Th w={120}>Data</Table.Th><Table.Th w={180}>Kategoria</Table.Th>
            <Table.Th>Përshkrimi</Table.Th><Table.Th ta="right">Shuma</Table.Th>
          </Table.Tr>
        </Table.Thead>
        <Table.Tbody>
          {rows.map((r) => (
            <Table.Tr key={r.line}>
              <Table.Td><Text size="sm" c="dimmed">{r.line}</Text></Table.Td>
              <Table.Td><Text size="sm">{formatDate(r.date)}</Text></Table.Td>
              <Table.Td><CategoryBadge name={r.category || "Të tjera"} /></Table.Td>
              <Table.Td><Text size="sm" lineClamp={1}>{r.description}</Text></Table.Td>
              <Table.Td ta="right"><Text size="sm" fw={600} className="num">{formatAmount(r.amountCents, r.currency)}</Text></Table.Td>
            </Table.Tr>
          ))}
        </Table.Tbody>
      </Table>
    </Table.ScrollContainer>
  );
}

export default function Import() {
  const navigate = useNavigate();
  const [step, setStep] = useState(0);
  const [file, setFile] = useState(null);
  const [busy, setBusy] = useState(false);
  const [preview, setPreview] = useState(null);
  const [failure, setFailure] = useState(null);
  const [result, setResult] = useState(null);

  function reset() {
    setStep(0);
    setFile(null);
    setPreview(null);
    setFailure(null);
    setResult(null);
  }

  // Step 1 → 2: always check first (dry run), nothing is written yet.
  async function check(f) {
    setFile(f);
    setBusy(true);
    setFailure(null);
    try {
      setPreview(await api.importCsv(f, true));
      setStep(1);
    } catch (err) {
      setFailure({ message: err.message, errors: err.body.errors || [], more: err.body.moreErrors || 0 });
    } finally {
      setBusy(false);
    }
  }

  async function run() {
    setBusy(true);
    setFailure(null);
    try {
      const res = await api.importCsv(file, false);
      await refreshData();
      setResult(res);
      setStep(2);
      notifyOk(`${res.inserted} shpenzime u shtuan`, "Importi përfundoi");
    } catch (err) {
      setFailure({ message: err.message, errors: err.body.errors || [], more: err.body.moreErrors || 0 });
    } finally {
      setBusy(false);
    }
  }

  const p = preview?.preview;
  return (
    <>
      <PageHeader title="Importo" description="Shto shpenzime historike nga një skedar CSV. Gjithçka ose asgjë: asnjë rresht nuk shtohet nëse ka gabime." />

      <Card mb="lg">
        <Stepper active={step} size="sm" allowNextStepsSelect={false} onStepClick={(s) => s < step && step < 2 && setStep(s)}>
          <Stepper.Step label="Skedari" description="Zgjidh CSV-në" icon={<IconFileUpload size={18} />}>
            <Stack mt="lg">
              {failure && (
                <Alert color="red" variant="light" icon={<IconAlertTriangle size={18} />} title={`${file?.name ?? "Skedari"} nuk u importua`}>
                  <Text size="sm" mb={failure.errors.length ? "xs" : 0}>
                    Asgjë nuk u shtua në databazë.{failure.errors.length ? " Rregullo këto rreshta dhe provo sërish:" : ` ${failure.message}`}
                  </Text>
                  {failure.errors.length > 0 && (
                    <ScrollArea.Autosize mah={220}>
                      <List size="sm" spacing={2}>{failure.errors.map((m, i) => <List.Item key={i}>{m}</List.Item>)}</List>
                      {failure.more > 0 && <Text size="sm" mt={4}>…dhe {failure.more} gabime të tjera.</Text>}
                    </ScrollArea.Autosize>
                  )}
                </Alert>
              )}
              <Dropzone
                onDrop={(files) => files[0] && check(files[0])}
                accept={["text/csv", "text/plain", ".csv", ".txt", "application/vnd.ms-excel"]}
                maxSize={32 * 1024 ** 2}
                multiple={false}
                loading={busy}
                radius="lg"
              >
                <Group justify="center" gap="xl" mih={170} style={{ pointerEvents: "none" }}>
                  <Dropzone.Accept><IconUpload size={52} stroke={1.4} color="var(--mantine-color-teal-6)" /></Dropzone.Accept>
                  <Dropzone.Reject><IconX size={52} stroke={1.4} color="var(--mantine-color-red-6)" /></Dropzone.Reject>
                  <Dropzone.Idle><IconFileSpreadsheet size={52} stroke={1.4} color="var(--mantine-color-dimmed)" /></Dropzone.Idle>
                  <div>
                    <Text size="lg" fw={600}>Tërhiq skedarin CSV këtu ose kliko për ta zgjedhur</Text>
                    <Text size="sm" c="dimmed" mt={6}>Së pari kontrollohet; asgjë nuk shtohet pa e konfirmuar ti.</Text>
                  </div>
                </Group>
              </Dropzone>
            </Stack>
          </Stepper.Step>

          <Stepper.Step label="Kontrolli" description="Shiko çfarë do shtohet" icon={<IconInfoCircle size={18} />}>
            {p && (
              <Stack mt="lg">
                {failure && (
                  <Alert color="red" variant="light" icon={<IconAlertTriangle size={18} />}>{failure.message}</Alert>
                )}
                <SimpleGrid cols={{ base: 1, sm: 3 }}>
                  <Card padding="md" shadow="none">
                    <Text size="xs" c="dimmed" tt="uppercase" fw={600}>Rreshta</Text>
                    <Text fz={24} fw={700} className="num">{formatInt(p.count)}</Text>
                  </Card>
                  <Card padding="md" shadow="none">
                    <Text size="xs" c="dimmed" tt="uppercase" fw={600}>Periudha</Text>
                    <Text fw={600} mt={6}>{formatDate(p.first)} – {formatDate(p.last)}</Text>
                  </Card>
                  <Card padding="md" shadow="none">
                    <Text size="xs" c="dimmed" tt="uppercase" fw={600}>Totali</Text>
                    <Group gap={6} mt={6}>
                      {Object.entries(p.byCurrency).sort().map(([code, cents]) => (
                        <Badge key={code} size="lg" variant="light" tt="none" className="num">{formatAmount(cents, code)}</Badge>
                      ))}
                    </Group>
                  </Card>
                </SimpleGrid>
                <Text fw={600} size="sm">Rreshtat e parë</Text>
                <RowsTable rows={p.sample} />
                {preview.income?.length > 0 && (
                  <Alert color="yellow" variant="light" icon={<IconInfoCircle size={18} />} title={`${preview.income.length} rreshta të ardhurash do kapërcehen`}>
                    Skedari ka shuma negative (shpenzime) dhe pozitive. Rreshtat pozitivë janë të ardhura dhe nuk importohen.
                  </Alert>
                )}
                <Alert color="gray" variant="light">Kujdes: importimi i të njëjtit skedar dy herë i dyfishon shpenzimet.</Alert>
                <Group justify="space-between">
                  <Button variant="default" onClick={reset}>Zgjidh skedar tjetër</Button>
                  <Button onClick={run} loading={busy} leftSection={<IconCheck size={16} />}>
                    Importo {formatInt(p.count)} shpenzime
                  </Button>
                </Group>
              </Stack>
            )}
          </Stepper.Step>

          <Stepper.Completed>
            {result && (
              <Stack align="center" gap="sm" py="xl">
                <ThemeIcon size={56} radius="xl" color="teal"><IconCheck size={30} /></ThemeIcon>
                <Text fw={700} size="lg">U importuan {formatInt(result.inserted)} shpenzime nga {result.fileName}</Text>
                {result.income?.length > 0 && <Text size="sm" c="dimmed">{result.income.length} rreshta të ardhurash u kapërcyen</Text>}
                {result.newCategories.length > 0 && (
                  <Group gap={6} justify="center" maw={640}>
                    <Text size="sm" c="dimmed">Kategori të reja:</Text>
                    {result.newCategories.map((c) => <CategoryBadge key={c} name={c} />)}
                  </Group>
                )}
                <Group mt="md">
                  <Button variant="default" onClick={reset}>Importo tjetër</Button>
                  <Button onClick={() => navigate("/expenses")}>Shiko shpenzimet</Button>
                </Group>
              </Stack>
            )}
          </Stepper.Completed>
        </Stepper>
      </Card>

      <Accordion variant="separated" radius="lg">
        <Accordion.Item value="format">
          <Accordion.Control icon={<IconInfoCircle size={18} />}>Formati i skedarit</Accordion.Control>
          <Accordion.Panel>
            <Text size="sm" mb="sm">
              Rreshti i parë ka emrat e kolonave (shqip ose anglisht, në çdo renditje). Ndarësi <Code>,</Code> <Code>;</Code> ose tab gjendet automatikisht.
              Eksportet e Monefy lexohen drejtpërdrejt.
            </Text>
            <Table.ScrollContainer minWidth={560}>
              <Table withTableBorder withColumnBorders fz="sm">
                <Table.Thead><Table.Tr><Table.Th>Kolona</Table.Th><Table.Th>E detyrueshme</Table.Th><Table.Th>Shënime</Table.Th></Table.Tr></Table.Thead>
                <Table.Tbody>
                  <Table.Tr><Table.Td><Code>data</Code> / <Code>date</Code></Table.Td><Table.Td>Po</Table.Td><Table.Td>2024-03-31, 31/03/2024, 31.03.2024 (dita para muajit)</Table.Td></Table.Tr>
                  <Table.Tr><Table.Td><Code>shuma</Code> / <Code>amount</Code></Table.Td><Table.Td>Po</Table.Td><Table.Td>1500, 1.500, 12,50, 1 234,50</Table.Td></Table.Tr>
                  <Table.Tr><Table.Td><Code>monedha</Code> / <Code>currency</Code></Table.Td><Table.Td>Jo</Table.Td><Table.Td>Bosh = ALL. Duhet të ekzistojë te Monedhat.</Table.Td></Table.Tr>
                  <Table.Tr><Table.Td><Code>kategoria</Code> / <Code>category</Code></Table.Td><Table.Td>Jo</Table.Td><Table.Td>Krijohet vetë nëse s'ekziston. Bosh = “Të tjera”.</Table.Td></Table.Tr>
                  <Table.Tr><Table.Td><Code>pershkrimi</Code> / <Code>description</Code></Table.Td><Table.Td>Jo</Table.Td><Table.Td /></Table.Tr>
                  <Table.Tr><Table.Td><Code>kursi</Code> / <Code>rate</Code></Table.Td><Table.Td>Jo</Table.Td><Table.Td>Kursi historik në ALL; bosh = kursi aktual.</Table.Td></Table.Tr>
                </Table.Tbody>
              </Table>
            </Table.ScrollContainer>
            <Code block mt="sm">{`data;shuma;monedha;kategoria;pershkrimi
31/03/2024;1500;;Ushqim;Market
01/04/2024;12,50;EUR;Transport;Taksi`}</Code>
          </Accordion.Panel>
        </Accordion.Item>
      </Accordion>
    </>
  );
}

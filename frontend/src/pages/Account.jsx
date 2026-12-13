import { useState } from "react";
import {
  Alert, Avatar, Button, Card, Group, SegmentedControl, SimpleGrid, Stack, Text, Title, PasswordInput, useMantineColorScheme,
} from "@mantine/core";
import { IconAlertCircle, IconDeviceDesktop, IconLock, IconMoon, IconSun } from "@tabler/icons-react";
import { api } from "../api.js";
import { useAuth } from "../auth.jsx";
import PageHeader from "../components/PageHeader.jsx";
import { notifyOk } from "../notify.js";
import { formatDate } from "../lib/format.js";
import { NewPasswordFields } from "./passwordFields.jsx";

export default function Account() {
  const { user, config } = useAuth();
  const { colorScheme, setColorScheme } = useMantineColorScheme();
  const [current, setCurrent] = useState("");
  const [pw, setPw] = useState({ password: "", confirm: "" });
  const [error, setError] = useState(null);
  const [busy, setBusy] = useState(false);

  async function submit(e) {
    e.preventDefault();
    setError(null);
    if (pw.password !== pw.confirm) return setError("Fjalëkalimet e reja nuk përputhen");
    setBusy(true);
    try {
      await api.changePassword(current, pw.password, pw.confirm);
      setCurrent("");
      setPw({ password: "", confirm: "" });
      notifyOk("Pajisjet e tjera u nxorën nga llogaria.", "Fjalëkalimi u ndryshua");
    } catch (err) {
      setError(err.message);
    } finally {
      setBusy(false);
    }
  }

  return (
    <>
      <PageHeader title="Llogaria" />
      <SimpleGrid cols={{ base: 1, md: 2 }} spacing="lg">
        <Stack gap="lg">
          <Card>
            <Group>
              <Avatar size={56} radius="xl" color="teal">{user.email.slice(0, 2).toUpperCase()}</Avatar>
              <div>
                <Text fw={600}>{user.email}</Text>
                {user.createdAt && <Text size="sm" c="dimmed">Anëtar që nga {formatDate(user.createdAt.slice(0, 10))}</Text>}
              </div>
            </Group>
          </Card>
          <Card>
            <Title order={2} mb={4}>Pamja</Title>
            <Text size="sm" c="dimmed" mb="md">Tema ruhet në këtë shfletues.</Text>
            <SegmentedControl
              fullWidth
              value={colorScheme}
              onChange={setColorScheme}
              data={[
                { value: "light", label: <Group gap={6} justify="center" wrap="nowrap"><IconSun size={16} />E çelur</Group> },
                { value: "dark", label: <Group gap={6} justify="center" wrap="nowrap"><IconMoon size={16} />E errët</Group> },
                { value: "auto", label: <Group gap={6} justify="center" wrap="nowrap"><IconDeviceDesktop size={16} />Sistemi</Group> },
              ]}
            />
          </Card>
          <Text size="sm" c="dimmed">
            Monedhat dhe kurset janë të përbashkëta për të gjitha llogaritë; kategoritë dhe shpenzimet janë vetëm të tuat.
          </Text>
        </Stack>

        <Card>
          <Title order={2} mb={4}>Ndrysho fjalëkalimin</Title>
          <Text size="sm" c="dimmed" mb="md">Pas ndryshimit, të gjitha pajisjet e tjera nxirren nga llogaria.</Text>
          <form onSubmit={submit}>
            <Stack>
              {error && <Alert color="red" variant="light" icon={<IconAlertCircle size={18} />}>{error}</Alert>}
              <input type="email" value={user.email} autoComplete="username" hidden readOnly />
              <PasswordInput label="Fjalëkalimi aktual" leftSection={<IconLock size={16} />} value={current}
                onChange={(e) => setCurrent(e.currentTarget.value)} autoComplete="current-password" required />
              <NewPasswordFields value={pw} onChange={setPw} min={config.minPasswordLen} />
              <Group justify="flex-end">
                <Button type="submit" loading={busy}>Ruaj</Button>
              </Group>
            </Stack>
          </form>
        </Card>
      </SimpleGrid>
    </>
  );
}

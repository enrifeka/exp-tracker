import { useState } from "react";
import { Link, Navigate, useNavigate } from "react-router-dom";
import { Alert, Anchor, Button, Card, Stack, Text, TextInput, Title } from "@mantine/core";
import { IconAlertCircle, IconAt } from "@tabler/icons-react";
import { api } from "../api.js";
import { useAuth } from "../auth.jsx";
import { notifyOk } from "../notify.js";
import { NewPasswordFields } from "./passwordFields.jsx";

export default function Register() {
  const { user, setUser, config } = useAuth();
  const navigate = useNavigate();
  const [email, setEmail] = useState("");
  const [pw, setPw] = useState({ password: "", confirm: "" });
  const [error, setError] = useState(null);
  const [busy, setBusy] = useState(false);

  if (user && !busy) return <Navigate to="/" replace />;

  async function submit(e) {
    e.preventDefault();
    setError(null);
    if (pw.password !== pw.confirm) return setError("Fjalëkalimet nuk përputhen");
    setBusy(true);
    try {
      const res = await api.register(email, pw.password, pw.confirm);
      setUser(res.user);
      notifyOk("Fillo duke shtuar kategoritë e tua.", "Llogaria u krijua");
      navigate("/categories", { replace: true });
    } catch (err) {
      setError(err.message);
      setBusy(false);
    }
  }

  return (
    <Card padding="xl" shadow="md">
      <form onSubmit={submit}>
        <Stack>
          <div>
            <Title order={2}>Krijo llogari</Title>
            <Text size="sm" c="dimmed">Kategoritë dhe shpenzimet e tua shihen vetëm nga ti.</Text>
          </div>
          {error && <Alert color="red" variant="light" icon={<IconAlertCircle size={18} />}>{error}</Alert>}
          <TextInput label="Email" type="email" leftSection={<IconAt size={16} />} value={email}
            onChange={(e) => setEmail(e.currentTarget.value)} autoComplete="username" required autoFocus />
          <NewPasswordFields value={pw} onChange={setPw} min={config.minPasswordLen} label="Fjalëkalimi" />
          <Button type="submit" loading={busy} fullWidth size="md" mt="xs">Krijo llogarinë</Button>
          <Text size="sm" ta="center" c="dimmed">
            Ke llogari? <Anchor component={Link} to="/login">Hyr</Anchor>
          </Text>
        </Stack>
      </form>
    </Card>
  );
}

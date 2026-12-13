import { useState } from "react";
import { Link, Navigate, useNavigate, useSearchParams } from "react-router-dom";
import { Alert, Anchor, Button, Card, PasswordInput, Stack, Text, TextInput, Title } from "@mantine/core";
import { IconAlertCircle, IconAt, IconLock } from "@tabler/icons-react";
import { api } from "../api.js";
import { useAuth } from "../auth.jsx";

// safeNext only allows local paths, never another site.
export function safeNext(next) {
  if (!next || !next.startsWith("/") || next.startsWith("//") || next.startsWith("/\\")) return "/";
  return next;
}

export default function Login() {
  const { user, setUser, config } = useAuth();
  const [params] = useSearchParams();
  const navigate = useNavigate();
  const next = safeNext(params.get("next"));
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState(null);
  const [busy, setBusy] = useState(false);

  if (user) return <Navigate to={next} replace />;

  async function submit(e) {
    e.preventDefault();
    setBusy(true);
    setError(null);
    try {
      const res = await api.login(email, password);
      setUser(res.user);
      navigate(next, { replace: true });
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
            <Title order={2}>Mirë se erdhe</Title>
            <Text size="sm" c="dimmed">Hyr për të parë shpenzimet e tua.</Text>
          </div>
          {error && <Alert color="red" variant="light" icon={<IconAlertCircle size={18} />}>{error}</Alert>}
          <TextInput label="Email" type="email" leftSection={<IconAt size={16} />} value={email}
            onChange={(e) => setEmail(e.currentTarget.value)} autoComplete="username" required autoFocus />
          <PasswordInput label="Fjalëkalimi" leftSection={<IconLock size={16} />} value={password}
            onChange={(e) => setPassword(e.currentTarget.value)} autoComplete="current-password" required />
          <Button type="submit" loading={busy} fullWidth size="md" mt="xs">Hyr</Button>
          {config.signup && (
            <Text size="sm" ta="center" c="dimmed">
              S'ke llogari? <Anchor component={Link} to="/register">Krijo një</Anchor>
            </Text>
          )}
        </Stack>
      </form>
    </Card>
  );
}

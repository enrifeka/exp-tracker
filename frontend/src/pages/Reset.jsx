import { useState } from "react";
import { useNavigate, useSearchParams } from "react-router-dom";
import { Alert, Button, Card, Code, Loader, Center, Stack, Text, TextInput, Title } from "@mantine/core";
import { useQuery } from "@tanstack/react-query";
import { IconAlertCircle, IconAt } from "@tabler/icons-react";
import { api } from "../api.js";
import { useAuth } from "../auth.jsx";
import { notifyOk } from "../notify.js";
import { NewPasswordFields } from "./passwordFields.jsx";

// Page for links made with `exp-tracker user reset-link <email>`.
export default function Reset() {
  const { setUser, config } = useAuth();
  const [params] = useSearchParams();
  const token = params.get("token") || "";
  const navigate = useNavigate();
  const info = useQuery({ queryKey: ["reset", token], queryFn: () => api.resetInfo(token), retry: false });
  const [pw, setPw] = useState({ password: "", confirm: "" });
  const [error, setError] = useState(null);
  const [busy, setBusy] = useState(false);

  async function submit(e) {
    e.preventDefault();
    setError(null);
    if (pw.password !== pw.confirm) return setError({ message: "Fjalëkalimet nuk përputhen" });
    setBusy(true);
    try {
      const res = await api.resetPassword(token, pw.password, pw.confirm);
      setUser(res.user);
      notifyOk("Mirë se erdhe!", "Fjalëkalimi u vendos");
      navigate("/", { replace: true });
    } catch (err) {
      setError(err);
      setBusy(false);
    }
  }

  const invalid = info.isError || error?.status === 410;
  return (
    <Card padding="xl" shadow="md">
      <Stack>
        <Title order={2}>Vendos fjalëkalimin</Title>
        {info.isLoading ? (
          <Center py="lg"><Loader /></Center>
        ) : invalid ? (
          <>
            <Alert color="red" variant="light" icon={<IconAlertCircle size={18} />}>
              {(info.error || error).message}
            </Alert>
            <Text size="sm" c="dimmed">
              Krijo një link të ri me <Code>exp-tracker user reset-link &lt;email&gt;</Code>.
            </Text>
          </>
        ) : (
          <form onSubmit={submit}>
            <Stack>
              {error && <Alert color="red" variant="light" icon={<IconAlertCircle size={18} />}>{error.message}</Alert>}
              <TextInput label="Email" leftSection={<IconAt size={16} />} value={info.data.email} readOnly autoComplete="username" />
              <NewPasswordFields value={pw} onChange={setPw} min={config.minPasswordLen} autoFocus />
              <Button type="submit" loading={busy} fullWidth size="md" mt="xs">Ruaj dhe hyr</Button>
            </Stack>
          </form>
        )}
      </Stack>
    </Card>
  );
}

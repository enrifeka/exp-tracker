import { PasswordInput, Progress, Stack, Text } from "@mantine/core";
import { IconLock } from "@tabler/icons-react";

/** New password + confirmation, with a simple strength meter. */
export function NewPasswordFields({ value, onChange, min, label = "Fjalëkalimi i ri", autoFocus }) {
  const pw = value.password;
  const score = [pw.length >= min, pw.length >= 12, /[A-Z]/.test(pw) && /[a-z]/.test(pw), /\d/.test(pw), /[^A-Za-z0-9]/.test(pw)]
    .filter(Boolean).length;
  const color = score <= 1 ? "red" : score <= 3 ? "yellow" : "teal";
  const mismatch = value.confirm && value.confirm !== pw;
  return (
    <Stack gap="sm">
      <div>
        <PasswordInput
          label={label}
          description={`Të paktën ${min} karaktere`}
          leftSection={<IconLock size={16} />}
          value={pw}
          onChange={(e) => onChange({ ...value, password: e.currentTarget.value })}
          minLength={min}
          autoComplete="new-password"
          autoFocus={autoFocus}
          required
        />
        {pw && <Progress value={(score / 5) * 100} color={color} size={4} mt={6} radius="xl" />}
      </div>
      <PasswordInput
        label="Përsërite"
        leftSection={<IconLock size={16} />}
        value={value.confirm}
        onChange={(e) => onChange({ ...value, confirm: e.currentTarget.value })}
        error={mismatch ? "Fjalëkalimet nuk përputhen" : null}
        minLength={min}
        autoComplete="new-password"
        required
      />
      {!pw && <Text size="xs" c="dimmed">Një frazë e gjatë është më e sigurt se një fjalë e komplikuar.</Text>}
    </Stack>
  );
}

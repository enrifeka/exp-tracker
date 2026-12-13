import { Paper, Stack, Text, ThemeIcon } from "@mantine/core";
import { IconMoodEmpty } from "@tabler/icons-react";

export default function EmptyState({ title, description, icon: Icon = IconMoodEmpty, children }) {
  return (
    <Paper withBorder p="xl" radius="lg" style={{ borderStyle: "dashed" }}>
      <Stack align="center" gap="xs" py="lg">
        <ThemeIcon size={48} radius="xl" variant="light" color="gray">
          <Icon size={26} stroke={1.5} />
        </ThemeIcon>
        <Text fw={600}>{title}</Text>
        {description && <Text c="dimmed" size="sm" ta="center" maw={420}>{description}</Text>}
        {children}
      </Stack>
    </Paper>
  );
}

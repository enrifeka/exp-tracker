import { Card, Group, Skeleton, Stack, Text, ThemeIcon } from "@mantine/core";

export default function StatCard({ label, value, unit, sub, icon: Icon, color = "teal", loading }) {
  return (
    <Card padding="lg">
      <Group justify="space-between" align="flex-start" wrap="nowrap">
        <Stack gap={4} style={{ minWidth: 0 }}>
          <Text size="xs" c="dimmed" tt="uppercase" fw={600} style={{ letterSpacing: 0.4 }}>{label}</Text>
          {loading ? (
            <Skeleton h={30} w={140} />
          ) : (
            <Text fw={700} fz={{ base: 22, xl: 24 }} lh={1.2} className="num" truncate title={typeof value === "string" ? `${value}${unit ? " " + unit : ""}` : undefined}>
              {value}
              {unit && <Text span fz="sm" fw={600} c="dimmed" ml={4}>{unit}</Text>}
            </Text>
          )}
          {sub && <Text size="xs" c="dimmed" truncate>{sub}</Text>}
        </Stack>
        {Icon && (
          <ThemeIcon size={38} radius="md" variant="light" color={color}>
            <Icon size={20} stroke={1.6} />
          </ThemeIcon>
        )}
      </Group>
    </Card>
  );
}

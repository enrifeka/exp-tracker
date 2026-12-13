import { useEffect } from "react";
import { Outlet, useLocation } from "react-router-dom";
import { Box, Center, Container, Group, Stack, Text } from "@mantine/core";
import { Brand, ColorSchemeToggle } from "./AppLayout.jsx";

const TITLES = { "/login": "Hyr", "/register": "Krijo llogari", "/reset": "Vendos fjalëkalimin" };

export default function AuthLayout() {
  const loc = useLocation();
  useEffect(() => {
    document.title = (TITLES[loc.pathname] ? TITLES[loc.pathname] + " · " : "") + "Shpenzimet";
  }, [loc.pathname]);

  return (
    <Box
      mih="100vh"
      style={{
        background:
          "radial-gradient(1200px 600px at 10% -10%, light-dark(var(--mantine-color-teal-1), rgba(18,184,134,0.12)), transparent 60%)," +
          "radial-gradient(900px 500px at 110% 110%, light-dark(var(--mantine-color-cyan-1), rgba(21,170,191,0.10)), transparent 60%)",
      }}
    >
      <Group justify="flex-end" p="md">
        <ColorSchemeToggle />
      </Group>
      <Center>
        <Container size={420} w="100%" pb={60}>
          <Stack align="center" gap={6} mb="lg">
            <Brand />
            <Text c="dimmed" size="sm">Mbaj shpenzimet nën kontroll, në çdo monedhë.</Text>
          </Stack>
          <Outlet />
        </Container>
      </Center>
    </Box>
  );
}

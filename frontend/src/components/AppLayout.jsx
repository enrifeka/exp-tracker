import { Suspense, useEffect } from "react";
import { NavLink as RouterLink, Outlet, useLocation, useNavigate } from "react-router-dom";
import {
  ActionIcon, AppShell, Avatar, Box, Burger, Button, Group, Kbd, Menu, NavLink, ScrollArea, Text, ThemeIcon,
  Tooltip, UnstyledButton, useComputedColorScheme, useMantineColorScheme,
} from "@mantine/core";
import { useDisclosure, useHotkeys } from "@mantine/hooks";
import {
  IconCategory, IconChevronDown, IconCoins, IconFileImport, IconLayoutDashboard, IconListDetails, IconLogout,
  IconMoon, IconPlus, IconSun, IconUser, IconWallet,
} from "@tabler/icons-react";
import { useAuth } from "../auth.jsx";
import PageLoader from "./PageLoader.jsx";
import { ExpenseEditorProvider, useExpenseEditor } from "./ExpenseEditor.jsx";

const NAV = [
  { to: "/", label: "Paneli", icon: IconLayoutDashboard, end: true },
  { to: "/expenses", label: "Shpenzimet", icon: IconListDetails },
  { to: "/categories", label: "Kategoritë", icon: IconCategory },
  { to: "/currencies", label: "Monedhat", icon: IconCoins },
  { to: "/import", label: "Importo", icon: IconFileImport },
];

const TITLES = { "/": "Paneli", "/expenses": "Shpenzimet", "/categories": "Kategoritë", "/currencies": "Monedhat", "/import": "Importo", "/account": "Llogaria" };

export function Brand() {
  return (
    <Group gap="xs" wrap="nowrap">
      <ThemeIcon size={34} radius="md" variant="gradient" gradient={{ from: "teal.5", to: "cyan.6", deg: 135 }}>
        <IconWallet size={20} stroke={1.8} />
      </ThemeIcon>
      <Text fw={700} size="lg" style={{ letterSpacing: -0.3 }}>Shpenzimet</Text>
    </Group>
  );
}

export function ColorSchemeToggle() {
  const { setColorScheme } = useMantineColorScheme();
  const computed = useComputedColorScheme("light", { getInitialValueInEffect: true });
  const dark = computed === "dark";
  return (
    <Tooltip label={dark ? "Temë e çelur" : "Temë e errët"}>
      <ActionIcon variant="default" size="lg" radius="md" aria-label="Ndrysho temën" onClick={() => setColorScheme(dark ? "light" : "dark")}>
        {dark ? <IconSun size={18} /> : <IconMoon size={18} />}
      </ActionIcon>
    </Tooltip>
  );
}

function AddButton() {
  const editor = useExpenseEditor();
  useHotkeys([["n", () => editor.openNew()]]);
  return (
    <Tooltip label={<Group gap={6}>Shortcut <Kbd size="xs">N</Kbd></Group>}>
      <Button leftSection={<IconPlus size={16} />} onClick={() => editor.openNew()} visibleFrom="xs">
        Shto shpenzim
      </Button>
    </Tooltip>
  );
}

function MobileAddButton() {
  const editor = useExpenseEditor();
  return (
    <ActionIcon size="lg" radius="md" hiddenFrom="xs" aria-label="Shto shpenzim" onClick={() => editor.openNew()}>
      <IconPlus size={18} />
    </ActionIcon>
  );
}

function UserMenu() {
  const { user, logout } = useAuth();
  const navigate = useNavigate();
  const initials = user.email.slice(0, 2).toUpperCase();
  return (
    <Menu position="bottom-end" width={240} shadow="md">
      <Menu.Target>
        <UnstyledButton aria-label="Llogaria">
          <Group gap={6} wrap="nowrap">
            <Avatar color="teal" radius="xl" size={34}>{initials}</Avatar>
            <IconChevronDown size={14} />
          </Group>
        </UnstyledButton>
      </Menu.Target>
      <Menu.Dropdown>
        <Menu.Label>
          <Text size="xs" truncate>{user.email}</Text>
        </Menu.Label>
        <Menu.Item leftSection={<IconUser size={16} />} onClick={() => navigate("/account")}>Llogaria</Menu.Item>
        <Menu.Divider />
        <Menu.Item
          color="red"
          leftSection={<IconLogout size={16} />}
          onClick={async () => {
            await logout();
            navigate("/login", { replace: true });
          }}
        >
          Dil
        </Menu.Item>
      </Menu.Dropdown>
    </Menu>
  );
}

export default function AppLayout() {
  const [opened, { toggle, close }] = useDisclosure();
  const loc = useLocation();

  useEffect(close, [loc.pathname, close]);
  useEffect(() => {
    const t = TITLES[loc.pathname];
    document.title = (t ? t + " · " : "") + "Shpenzimet";
  }, [loc.pathname]);

  return (
    <ExpenseEditorProvider>
      <AppShell
        header={{ height: 64 }}
        navbar={{ width: 248, breakpoint: "sm", collapsed: { mobile: !opened } }}
        padding={{ base: "md", sm: "xl" }}
      >
        <AppShell.Header px="md">
          <Group h="100%" justify="space-between" wrap="nowrap">
            <Group gap="sm" wrap="nowrap">
              <Burger opened={opened} onClick={toggle} hiddenFrom="sm" size="sm" aria-label="Menuja" />
              <Brand />
            </Group>
            <Group gap="sm" wrap="nowrap">
              <AddButton />
              <MobileAddButton />
              <ColorSchemeToggle />
              <UserMenu />
            </Group>
          </Group>
        </AppShell.Header>

        <AppShell.Navbar p="sm">
          <AppShell.Section grow component={ScrollArea}>
            {NAV.map((item) => (
              <NavLink
                key={item.to}
                component={RouterLink}
                to={item.to}
                end={item.end}
                label={item.label}
                leftSection={<item.icon size={19} stroke={1.6} />}
                style={{ borderRadius: "var(--mantine-radius-md)" }}
                mb={4}
                fw={500}
                active={item.end ? loc.pathname === item.to : loc.pathname.startsWith(item.to)}
              />
            ))}
          </AppShell.Section>
          <AppShell.Section>
            <Box p="xs">
              <Text size="xs" c="dimmed">
                Monedhat janë të përbashkëta; kategoritë dhe shpenzimet janë vetëm të tuat.
              </Text>
            </Box>
          </AppShell.Section>
        </AppShell.Navbar>

        <AppShell.Main>
          <Box maw={1280} mx="auto">
            <Suspense fallback={<PageLoader />}>
              <Outlet />
            </Suspense>
          </Box>
        </AppShell.Main>
      </AppShell>
    </ExpenseEditorProvider>
  );
}

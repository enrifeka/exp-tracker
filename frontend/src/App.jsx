import { lazy, Suspense } from "react";
import { Navigate, Route, Routes, useLocation } from "react-router-dom";
import { Center, Loader, Stack, Text } from "@mantine/core";
import { useAuth } from "./auth.jsx";
import AppLayout from "./components/AppLayout.jsx";
import AuthLayout from "./components/AuthLayout.jsx";
import PageLoader from "./components/PageLoader.jsx";

const Login = lazy(() => import("./pages/Login.jsx"));
const Register = lazy(() => import("./pages/Register.jsx"));
const Reset = lazy(() => import("./pages/Reset.jsx"));
const Dashboard = lazy(() => import("./pages/Dashboard.jsx"));
const Expenses = lazy(() => import("./pages/Expenses.jsx"));
const Categories = lazy(() => import("./pages/Categories.jsx"));
const Currencies = lazy(() => import("./pages/Currencies.jsx"));
const Import = lazy(() => import("./pages/Import.jsx"));
const Account = lazy(() => import("./pages/Account.jsx"));
const NotFound = lazy(() => import("./pages/NotFound.jsx"));

function RequireUser({ children }) {
  const { user } = useAuth();
  const loc = useLocation();
  if (!user) {
    const next = loc.pathname === "/" ? "" : "?next=" + encodeURIComponent(loc.pathname + loc.search);
    return <Navigate to={"/login" + next} replace />;
  }
  return children;
}

export default function App() {
  const { loading, error, config } = useAuth();
  if (loading) {
    return (
      <Center h="100vh">
        <Loader />
      </Center>
    );
  }
  if (error) {
    return (
      <Center h="100vh">
        <Stack align="center" gap={4}>
          <Text fw={600}>Serveri nuk u arrit</Text>
          <Text c="dimmed" size="sm">{error}</Text>
        </Stack>
      </Center>
    );
  }

  return (
    <Suspense fallback={<PageLoader />}>
      <Routes>
        <Route element={<AuthLayout />}>
          <Route path="/login" element={<Login />} />
          {config.signup && <Route path="/register" element={<Register />} />}
          <Route path="/reset" element={<Reset />} />
        </Route>
        <Route element={<RequireUser><AppLayout /></RequireUser>}>
          <Route path="/" element={<Dashboard />} />
          <Route path="/expenses" element={<Expenses />} />
          <Route path="/expenses/new" element={<Expenses openNew />} />
          <Route path="/expenses/:id/edit" element={<Expenses />} />
          <Route path="/categories" element={<Categories />} />
          <Route path="/currencies" element={<Currencies />} />
          <Route path="/import" element={<Import />} />
          <Route path="/account" element={<Account />} />
          <Route path="*" element={<NotFound />} />
        </Route>
      </Routes>
    </Suspense>
  );
}

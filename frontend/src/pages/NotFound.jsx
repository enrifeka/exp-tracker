import { Link } from "react-router-dom";
import { Button } from "@mantine/core";
import { IconMapOff } from "@tabler/icons-react";
import EmptyState from "../components/EmptyState.jsx";

export default function NotFound() {
  return (
    <EmptyState icon={IconMapOff} title="Faqja nuk u gjet" description="Linku mund të jetë i vjetër ose i gabuar.">
      <Button component={Link} to="/" variant="default" mt="sm">Kthehu te Paneli</Button>
    </EmptyState>
  );
}

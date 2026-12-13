import { Badge } from "@mantine/core";
import { categoryColor } from "../theme.js";

export default function CategoryBadge({ name, ...rest }) {
  return (
    <Badge color={categoryColor(name)} variant="light" tt="none" fw={500} size="md" {...rest}>
      {name}
    </Badge>
  );
}

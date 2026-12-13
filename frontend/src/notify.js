import { notifications } from "@mantine/notifications";

export const notifyOk = (message, title) =>
  notifications.show({ color: "teal", title, message, autoClose: 3500 });

export const notifyError = (err, title = "Gabim") =>
  notifications.show({ color: "red", title, message: typeof err === "string" ? err : err?.message, autoClose: 6000 });

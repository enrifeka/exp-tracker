import { Center, Loader } from "@mantine/core";

export default function PageLoader() {
  return (
    <Center h={240}>
      <Loader type="dots" />
    </Center>
  );
}

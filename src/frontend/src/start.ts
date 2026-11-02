import { createStart } from "@tanstack/react-start";
import { connectErrorAdapter } from "@/lib/api/connect-error-adapter";

export const startInstance = createStart(() => ({
  serializationAdapters: [connectErrorAdapter],
}));

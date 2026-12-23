import { createCsrfMiddleware, createStart } from "@tanstack/react-start";
import { connectErrorAdapter } from "@/lib/api/connect-error-adapter";

// Server functions act with the session cookie of the browser. SameSite=Lax
// keeps other sites out, but not the other hosts of the same domain, nor
// links that call a function by GET. The framework adds this check by itself
// only while there is no start file. Clients of the Go API are not affected:
// they do not call server functions.
const csrfMiddleware = createCsrfMiddleware({
  filter: (ctx) => ctx.handlerType === "serverFn",
});

export const startInstance = createStart(() => ({
  requestMiddleware: [csrfMiddleware],
  serializationAdapters: [connectErrorAdapter],
}));

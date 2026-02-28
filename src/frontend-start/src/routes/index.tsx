import { createFileRoute, useRouter } from "@tanstack/react-router";
import { useEffect } from "react";
import { useAuth } from "@/lib/auth-context";

export const Route = createFileRoute("/")({
  component: IndexRedirect,
});

function IndexRedirect() {
  const router = useRouter();
  const { isAuthenticated, isReady } = useAuth();

  useEffect(() => {
    if (isReady) {
      void router.navigate({ to: isAuthenticated ? "/home" : "/login" });
    }
  }, [isAuthenticated, isReady, router]);

  return null;
}

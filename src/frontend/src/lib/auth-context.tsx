import type { ReactNode } from "react";
import { createContext, useCallback, useContext } from "react";
import { isViewerOnlyUser, useCurrentSession, useLogout } from "@/lib/api/auth";
import type { User } from "@/lib/api/proto";

interface AuthState {
  user: User | null;
  isAuthenticated: boolean;
  isAdmin: boolean;
  isViewer: boolean;
  canManageSelf: boolean;
  isLoading: boolean;
  sessionRevision: number;
  logout: () => void;
}

const AuthContext = createContext<AuthState | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const sessionQuery = useCurrentSession();
  const logoutMutation = useLogout();
  const session = sessionQuery.data;
  const user = session?.user ?? null;
  const isAdmin = user?.roles?.includes(2) ?? false;
  const isViewer = isViewerOnlyUser(user);

  const logout = useCallback(() => {
    logoutMutation.mutate();
  }, [logoutMutation]);

  return (
    <AuthContext.Provider
      value={{
        user,
        isAuthenticated: !!user,
        isAdmin,
        isViewer,
        canManageSelf: session?.canManageSelf ?? false,
        isLoading: sessionQuery.isPending,
        sessionRevision: sessionQuery.dataUpdatedAt,
        logout,
      }}
    >
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth(): AuthState {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error("useAuth must be used within AuthProvider");
  return ctx;
}

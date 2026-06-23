import type { ReactNode } from "react";
import { createContext, useCallback, useContext } from "react";
import { useCurrentSession, useLogout } from "@/lib/api/auth";
import type { User } from "@/lib/api/proto";

interface AuthState {
  user: User | null;
  accessToken: string | null;
  refreshToken: string | null;
  isAuthenticated: boolean;
  isAdmin: boolean;
  isViewer: boolean;
  isLoading: boolean;
  logout: () => void;
}

const AuthContext = createContext<AuthState | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const sessionQuery = useCurrentSession();
  const logoutMutation = useLogout();
  const session = sessionQuery.data;
  const user = session?.user ?? null;
  const accessToken = session?.accessToken ?? null;
  const refreshToken = session?.refreshToken ?? null;
  const isAdmin = user?.roles?.includes(2) ?? false;
  const isViewer = (user?.roles?.includes(3) ?? false) && !isAdmin;

  const logout = useCallback(() => {
    logoutMutation.mutate();
  }, [logoutMutation]);

  return (
    <AuthContext.Provider
      value={{
        user,
        accessToken,
        refreshToken,
        isAuthenticated: !!accessToken && !!user,
        isAdmin,
        isViewer,
        isLoading: sessionQuery.isPending,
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

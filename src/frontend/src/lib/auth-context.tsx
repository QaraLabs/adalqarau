import type { ReactNode } from "react";
import { UserRole } from "@proto/shared/v1/shared_pb";
import { createContext, useCallback, useContext } from "react";
import {
  isParticipantOnlyUser,
  isViewerOnlyUser,
  useCurrentSession,
  useLogout,
} from "@/lib/api/auth";
import type { User } from "@/lib/api/proto";
import { privateSessionScope } from "@/lib/api/query-keys";

interface AuthState {
  user: User | null;
  isAuthenticated: boolean;
  isAdmin: boolean;
  isViewer: boolean;
  isParticipant: boolean;
  isParticipantOnly: boolean;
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
  const isAdmin = user?.roles?.includes(UserRole.ADMIN) ?? false;
  const isViewer = isViewerOnlyUser(user);
  const isParticipant = user?.roles?.includes(UserRole.PARTICIPANT) ?? false;
  const isParticipantOnly = isParticipantOnlyUser(user);

  const logout = useCallback(() => {
    logoutMutation.mutate();
  }, [logoutMutation]);

  return (
    <AuthContext.Provider
      // Remount observers so placeholderData cannot retain the previous viewer.
      key={privateSessionScope(session)}
      value={{
        user,
        isAuthenticated: !!user,
        isAdmin,
        isViewer,
        isParticipant,
        isParticipantOnly,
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

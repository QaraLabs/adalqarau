import type { ReactNode } from "react";
import { createClient } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import {
  createContext,
  useContext,
  useState,
  useEffect,
  useCallback,
} from "react";
import { hasValidJwtTtl } from "@/lib/auth";
import { AuthService } from "@/shared/api/proto";
import type { User } from "@/shared/api/proto";
import { API_BASE_URL } from "@/shared/config";

interface AuthState {
  user: User | null;
  accessToken: string | null;
  refreshToken: string | null;
  isReady: boolean;
  isAuthenticated: boolean;
  isAdmin: boolean;
  isViewer: boolean;
  login: (accessToken: string, refreshToken: string, user: User) => void;
  setTokens: (accessToken: string, refreshToken: string, user: User) => void;
  logout: () => void;
}

const STORAGE_KEY = "adalq-auth";
const publicTransport = createConnectTransport({ baseUrl: API_BASE_URL });
const publicAuth = createClient(AuthService, publicTransport);

interface PersistedAuthState {
  user: User | null;
  accessToken: string | null;
  refreshToken: string | null;
}

function persistAuthState(state: PersistedAuthState) {
  try {
    if (state.accessToken) {
      localStorage.setItem(STORAGE_KEY, JSON.stringify(state));
    } else {
      localStorage.removeItem(STORAGE_KEY);
    }
  } catch {}
}

function loadPersisted(): {
  user: User | null;
  accessToken: string | null;
  refreshToken: string | null;
} {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (raw) return JSON.parse(raw);
  } catch {}
  return { user: null, accessToken: null, refreshToken: null };
}

// Module-level ref for use outside React (transport interceptor)
// Initialize synchronously from localStorage so the first request on refresh
// has a token before the React effect cycle runs.
const _persisted = loadPersisted();
export const authRef = {
  accessToken: _persisted.accessToken,
  refreshToken: _persisted.refreshToken,
  setTokens: (at: string, rt: string, u: User) => {
    authRef.accessToken = at;
    authRef.refreshToken = rt;
    persistAuthState({ user: u, accessToken: at, refreshToken: rt });
  },
  logout: () => {
    authRef.accessToken = null;
    authRef.refreshToken = null;
    persistAuthState({ user: null, accessToken: null, refreshToken: null });
  },
};

const AuthContext = createContext<AuthState | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const initial = loadPersisted();
  const [user, setUser] = useState<User | null>(initial.user);
  const [accessToken, setAccessToken] = useState<string | null>(
    initial.accessToken,
  );
  const [refreshToken, setRefreshToken] = useState<string | null>(
    initial.refreshToken,
  );
  const [isReady, setIsReady] = useState(false);

  const login = useCallback((at: string, rt: string, u: User) => {
    // Sync authRef immediately so the transport interceptor sees fresh tokens
    // before React commits — prevents stale-token 401 after bootstrap refresh.
    authRef.accessToken = at;
    authRef.refreshToken = rt;
    setAccessToken(at);
    setRefreshToken(rt);
    setUser(u);
  }, []);

  const logout = useCallback(() => {
    authRef.accessToken = null;
    authRef.refreshToken = null;
    setAccessToken(null);
    setRefreshToken(null);
    setUser(null);
  }, []);

  useEffect(() => {
    persistAuthState({ user, accessToken, refreshToken });
  }, [user, accessToken, refreshToken]);

  useEffect(() => {
    authRef.setTokens = login;
    authRef.logout = logout;
  }, [login, logout]);

  useEffect(() => {
    let cancelled = false;

    async function bootstrapAuth() {
      if (!refreshToken) {
        setIsReady(true);
        return;
      }

      if (accessToken && user && hasValidJwtTtl(accessToken, 30)) {
        setIsReady(true);
        return;
      }

      try {
        const res = await publicAuth.refreshToken({ refreshToken });
        if (cancelled) return;
        if (res.user) {
          login(res.accessToken, res.refreshToken, res.user);
          return;
        }

        logout();
      } catch {
        if (cancelled) return;
        logout();
      } finally {
        if (!cancelled) setIsReady(true);
      }
    }

    void bootstrapAuth();

    return () => {
      cancelled = true;
    };
  }, [accessToken, refreshToken, user, login, logout]);

  const isAdmin = user?.roles?.includes(2) ?? false;
  const isViewer = (user?.roles?.includes(3) ?? false) && !isAdmin;

  return (
    <AuthContext.Provider
      value={{
        user,
        accessToken,
        refreshToken,
        isReady,
        isAuthenticated: !!accessToken && !!user,
        isAdmin,
        isViewer,
        login,
        setTokens: login,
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

// Read auth state outside React (for beforeLoad hooks)
export function getPersistedAuth() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (raw)
      return JSON.parse(raw) as {
        accessToken: string | null;
        user: { roles?: number[] } | null;
      };
  } catch {}
  return { accessToken: null, user: null };
}

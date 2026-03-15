import type { ReactNode } from "react";
import { createContext, useCallback, useContext, useState } from "react";
import type { User } from "@/shared/api/proto";

const STORAGE_KEY = "adalq-auth";

interface Persisted {
  user: User;
  accessToken: string;
  refreshToken: string;
}

function load(): Persisted | null {
  try {
    const raw =
      typeof window !== "undefined" ? localStorage.getItem(STORAGE_KEY) : null;
    return raw ? (JSON.parse(raw) as Persisted) : null;
  } catch {
    return null;
  }
}

function save(p: Persisted) {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(p));
  } catch {}
}

function clear() {
  try {
    localStorage.removeItem(STORAGE_KEY);
  } catch {}
}

// Plain object read by the transport interceptor (outside React).
// Initialized synchronously so the very first request after reload has a token.
const _initial = load();
export const authSession: {
  accessToken: string | null;
  refreshToken: string | null;
  user: User | null;
} = {
  accessToken: _initial?.accessToken ?? null,
  refreshToken: _initial?.refreshToken ?? null,
  user: _initial?.user ?? null,
};

interface AuthState {
  user: User | null;
  isAuthenticated: boolean;
  isAdmin: boolean;
  isViewer: boolean;
  login: (accessToken: string, refreshToken: string, user: User) => void;
  logout: () => void;
}

const AuthContext = createContext<AuthState | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(() => _initial?.user ?? null);
  const [accessToken, setAccessToken] = useState<string | null>(
    () => _initial?.accessToken ?? null,
  );

  const login = useCallback((at: string, rt: string, u: User) => {
    authSession.accessToken = at;
    authSession.refreshToken = rt;
    authSession.user = u;
    save({ accessToken: at, refreshToken: rt, user: u });
    setAccessToken(at);
    setUser(u);
  }, []);

  const logout = useCallback(() => {
    authSession.accessToken = null;
    authSession.refreshToken = null;
    authSession.user = null;
    clear();
    setAccessToken(null);
    setUser(null);
  }, []);

  const isAdmin = user?.roles?.includes(2) ?? false;
  const isViewer = (user?.roles?.includes(3) ?? false) && !isAdmin;

  return (
    <AuthContext.Provider
      value={{
        user,
        isAuthenticated: !!accessToken && !!user,
        isAdmin,
        isViewer,
        login,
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

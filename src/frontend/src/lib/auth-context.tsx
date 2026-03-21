import type { ReactNode } from "react";
import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useState,
} from "react";
import type { User } from "@/shared/api/proto";

const STORAGE_KEY = "adalq-auth";

interface Persisted {
  user: User;
  accessToken: string;
  refreshToken: string;
}

interface AuthSessionSnapshot {
  accessToken: string | null;
  refreshToken: string | null;
  user: User | null;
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

let currentSnapshot: AuthSessionSnapshot = {
  accessToken: authSession.accessToken,
  refreshToken: authSession.refreshToken,
  user: authSession.user,
};

const listeners = new Set<() => void>();

function emitAuthSessionChange() {
  for (const listener of listeners) {
    listener();
  }
}

function getAuthSessionSnapshot(): AuthSessionSnapshot {
  return currentSnapshot;
}

function subscribeAuthSession(listener: () => void) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

export function setAuthSession(snapshot: AuthSessionSnapshot) {
  authSession.accessToken = snapshot.accessToken;
  authSession.refreshToken = snapshot.refreshToken;
  authSession.user = snapshot.user;
  currentSnapshot = {
    accessToken: snapshot.accessToken,
    refreshToken: snapshot.refreshToken,
    user: snapshot.user,
  };

  if (snapshot.accessToken && snapshot.refreshToken && snapshot.user) {
    save({
      accessToken: snapshot.accessToken,
      refreshToken: snapshot.refreshToken,
      user: snapshot.user,
    });
  } else {
    clear();
  }

  emitAuthSessionChange();
}

export function updateAuthSession(
  updater: (snapshot: AuthSessionSnapshot) => AuthSessionSnapshot,
) {
  setAuthSession(updater(getAuthSessionSnapshot()));
}

export function clearAuthSession() {
  setAuthSession({
    accessToken: null,
    refreshToken: null,
    user: null,
  });
}

interface AuthState {
  user: User | null;
  accessToken: string | null;
  refreshToken: string | null;
  isAuthenticated: boolean;
  isAdmin: boolean;
  isViewer: boolean;
  login: (accessToken: string, refreshToken: string, user: User) => void;
  logout: () => void;
}

const AuthContext = createContext<AuthState | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [session, setSession] = useState<AuthSessionSnapshot>(() =>
    getAuthSessionSnapshot(),
  );

  useEffect(
    () => subscribeAuthSession(() => setSession(getAuthSessionSnapshot())),
    [],
  );

  const login = useCallback((at: string, rt: string, u: User) => {
    setAuthSession({
      accessToken: at,
      refreshToken: rt,
      user: u,
    });
  }, []);

  const logout = useCallback(() => {
    clearAuthSession();
  }, []);

  const isAdmin = session.user?.roles?.includes(2) ?? false;
  const isViewer = (session.user?.roles?.includes(3) ?? false) && !isAdmin;

  return (
    <AuthContext.Provider
      value={{
        user: session.user,
        accessToken: session.accessToken,
        refreshToken: session.refreshToken,
        isAuthenticated: !!session.accessToken && !!session.user,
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

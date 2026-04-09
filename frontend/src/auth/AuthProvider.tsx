import {
  createContext,
  useCallback,
  useContext,
  useMemo,
  useState,
  type ReactNode,
} from "react";
import { clearSession, getStoredUser, getToken, setSession } from "@/api/client";
import type { User } from "@/types";

type AuthState = {
  user: User | null;
  token: string | null;
  ready: boolean;
};

type AuthContextValue = AuthState & {
  login: (token: string, user: User) => void;
  logout: () => void;
};

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [state, setState] = useState<AuthState>(() => {
    const token = getToken();
    const u = getStoredUser();
    return {
      token,
      user: u ? { id: u.id, name: u.name, email: u.email } : null,
      ready: true,
    };
  });

  const login = useCallback((token: string, user: User) => {
    setSession(token, user);
    setState({ token, user, ready: true });
  }, []);

  const logout = useCallback(() => {
    clearSession();
    setState({ token: null, user: null, ready: true });
  }, []);

  const value = useMemo(
    () => ({
      ...state,
      login,
      logout,
    }),
    [state, login, logout],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error("useAuth outside provider");
  return ctx;
}

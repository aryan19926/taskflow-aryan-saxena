import { Link } from "react-router-dom";
import { useAuth } from "@/auth/AuthProvider";
import { useTheme } from "@/theme/ThemeProvider";

export function Navbar() {
  const { user, logout } = useAuth();
  const { mode, setMode } = useTheme();

  function cycleTheme() {
    const order = ["system", "light", "dark"] as const;
    const i = order.indexOf(mode);
    setMode(order[(i + 1) % order.length]);
  }

  return (
    <header className="border-b border-stone-200 bg-surface shadow-sm dark:border-stone-700">
      <div className="mx-auto flex max-w-6xl items-center justify-between gap-4 px-4 py-3 sm:px-6">
        <Link to="/projects" className="text-lg font-semibold tracking-tight text-ink">
          Task<span className="text-brand">Flow</span>
        </Link>
        <div className="flex items-center gap-2 text-sm sm:gap-3">
          <button
            type="button"
            onClick={cycleTheme}
            className="rounded-lg border border-stone-300 px-2 py-1.5 text-xs font-medium text-ink-muted hover:bg-surface-muted dark:border-stone-600"
            title="Theme: system / light / dark"
          >
            {mode === "system" ? "Auto" : mode === "dark" ? "Dark" : "Light"}
          </button>
          {user ? (
            <>
              <span className="hidden text-ink-muted sm:inline">{user.name}</span>
              <button
                type="button"
                onClick={() => logout()}
                className="rounded-lg border border-stone-300 px-3 py-1.5 font-medium text-ink transition hover:bg-surface-muted dark:border-stone-600"
              >
                Log out
              </button>
            </>
          ) : (
            <div className="flex gap-2">
              <Link
                to="/login"
                className="rounded-lg px-3 py-1.5 font-medium text-ink-muted hover:text-ink"
              >
                Sign in
              </Link>
              <Link
                to="/register"
                className="rounded-lg bg-brand px-3 py-1.5 font-semibold text-white hover:opacity-95"
              >
                Register
              </Link>
            </div>
          )}
        </div>
      </div>
    </header>
  );
}

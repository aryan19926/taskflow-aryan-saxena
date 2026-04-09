import { useState } from "react";
import { Link, useNavigate, useLocation } from "react-router-dom";
import { useMutation } from "@tanstack/react-query";
import { login, ApiError } from "@/api/client";
import { useAuth } from "@/auth/AuthProvider";

export function LoginPage() {
  const nav = useNavigate();
  const loc = useLocation();
  const { login: setAuth } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [fieldErr, setFieldErr] = useState<Record<string, string>>({});

  const m = useMutation({
    mutationFn: () => login({ email: email.trim(), password }),
    onSuccess: (data) => {
      setAuth(data.token, data.user);
      const to = (loc.state as { from?: string } | null)?.from ?? "/projects";
      nav(to, { replace: true });
    },
  });

  function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    setFieldErr({});
    const f: Record<string, string> = {};
    if (!email.trim()) f.email = "is required";
    if (!password) f.password = "is required";
    if (Object.keys(f).length) {
      setFieldErr(f);
      return;
    }
    m.mutate();
  }

  const apiFields =
    m.error instanceof ApiError && m.error.body?.fields ? m.error.body.fields : {};

  return (
    <div className="mx-auto flex min-h-[calc(100vh-56px)] max-w-md flex-col justify-center px-4 py-10">
      <div className="rounded-2xl border border-stone-200 bg-surface p-6 shadow-card dark:border-stone-700">
        <h1 className="text-2xl font-semibold text-ink">Welcome back</h1>
        <p className="mt-1 text-sm text-ink-muted">Sign in to your TaskFlow account.</p>
        <form onSubmit={onSubmit} className="mt-6 space-y-4">
          <div>
            <label className="block text-sm font-medium text-ink">Email</label>
            <input
              className="mt-1 w-full rounded-lg border border-stone-300 bg-white px-3 py-2 text-ink outline-none ring-brand focus:ring-2 dark:border-stone-600 dark:bg-stone-900"
              type="email"
              autoComplete="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
            />
            {(fieldErr.email || apiFields.email) && (
              <p className="mt-1 text-sm text-danger">{fieldErr.email ?? apiFields.email}</p>
            )}
          </div>
          <div>
            <label className="block text-sm font-medium text-ink">Password</label>
            <input
              className="mt-1 w-full rounded-lg border border-stone-300 bg-white px-3 py-2 text-ink outline-none ring-brand focus:ring-2 dark:border-stone-600 dark:bg-stone-900"
              type="password"
              autoComplete="current-password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
            />
            {(fieldErr.password || apiFields.password) && (
              <p className="mt-1 text-sm text-danger">{fieldErr.password ?? apiFields.password}</p>
            )}
          </div>
          {m.isError && (
            <p className="text-sm text-danger" role="alert">
              {m.error instanceof ApiError ? m.error.message : "Something went wrong"}
            </p>
          )}
          <button
            type="submit"
            disabled={m.isPending}
            className="w-full rounded-lg bg-brand px-4 py-2.5 font-semibold text-white shadow hover:opacity-95 disabled:opacity-60"
          >
            {m.isPending ? "Signing in…" : "Sign in"}
          </button>
        </form>
        <p className="mt-4 text-center text-sm text-ink-muted">
          No account?{" "}
          <Link className="font-medium text-brand hover:underline" to="/register">
            Register
          </Link>
        </p>
      </div>
    </div>
  );
}

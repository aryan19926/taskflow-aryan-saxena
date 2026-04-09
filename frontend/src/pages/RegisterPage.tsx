import { useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { useMutation } from "@tanstack/react-query";
import { register, ApiError } from "@/api/client";
import { useAuth } from "@/auth/AuthProvider";

export function RegisterPage() {
  const nav = useNavigate();
  const { login: setAuth } = useAuth();
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [fieldErr, setFieldErr] = useState<Record<string, string>>({});

  const m = useMutation({
    mutationFn: () =>
      register({
        name: name.trim(),
        email: email.trim(),
        password,
      }),
    onSuccess: (data) => {
      setAuth(data.token, data.user);
      nav("/projects", { replace: true });
    },
  });

  function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    setFieldErr({});
    const f: Record<string, string> = {};
    if (!name.trim()) f.name = "is required";
    if (!email.trim()) f.email = "is required";
    if (!password) f.password = "is required";
    else if (password.length < 8) f.password = "must be at least 8 characters";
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
        <h1 className="text-2xl font-semibold text-ink">Create account</h1>
        <p className="mt-1 text-sm text-ink-muted">Start managing projects and tasks.</p>
        <form onSubmit={onSubmit} className="mt-6 space-y-4">
          <div>
            <label className="block text-sm font-medium text-ink">Name</label>
            <input
              className="mt-1 w-full rounded-lg border border-stone-300 bg-white px-3 py-2 text-ink outline-none ring-brand focus:ring-2 dark:border-stone-600 dark:bg-stone-900"
              autoComplete="name"
              value={name}
              onChange={(e) => setName(e.target.value)}
            />
            {(fieldErr.name || apiFields.name) && (
              <p className="mt-1 text-sm text-danger">{fieldErr.name ?? apiFields.name}</p>
            )}
          </div>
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
              autoComplete="new-password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
            />
            {(fieldErr.password || apiFields.password) && (
              <p className="mt-1 text-sm text-danger">{fieldErr.password ?? apiFields.password}</p>
            )}
          </div>
          {m.isError && !(m.error instanceof ApiError && m.error.body?.fields) && (
            <p className="text-sm text-danger" role="alert">
              {m.error instanceof ApiError ? m.error.message : "Something went wrong"}
            </p>
          )}
          <button
            type="submit"
            disabled={m.isPending}
            className="w-full rounded-lg bg-brand px-4 py-2.5 font-semibold text-white shadow hover:opacity-95 disabled:opacity-60"
          >
            {m.isPending ? "Creating…" : "Create account"}
          </button>
        </form>
        <p className="mt-4 text-center text-sm text-ink-muted">
          Already have an account?{" "}
          <Link className="font-medium text-brand hover:underline" to="/login">
            Sign in
          </Link>
        </p>
      </div>
    </div>
  );
}

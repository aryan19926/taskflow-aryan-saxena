import { useState } from "react";
import { Link } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createProject, listProjects, ApiError } from "@/api/client";

const PAGE_SIZE = 12;

export function ProjectsPage() {
  const qc = useQueryClient();
  const [page, setPage] = useState(1);
  const q = useQuery({
    queryKey: ["projects", page, PAGE_SIZE],
    queryFn: () => listProjects({ page, limit: PAGE_SIZE }),
  });
  const [open, setOpen] = useState(false);
  const [name, setName] = useState("");
  const [desc, setDesc] = useState("");
  const [err, setErr] = useState<string | null>(null);

  const create = useMutation({
    mutationFn: () => createProject({ name: name.trim(), description: desc || undefined }),
    onSuccess: () => {
      setOpen(false);
      setName("");
      setDesc("");
      setErr(null);
      setPage(1);
      void qc.invalidateQueries({ queryKey: ["projects"] });
    },
    onError: (e: unknown) => {
      setErr(e instanceof ApiError ? e.message : "Failed to create project");
    },
  });

  return (
    <div className="mx-auto max-w-6xl px-4 py-8 sm:px-6">
      <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-2xl font-semibold text-ink">Projects</h1>
          <p className="text-sm text-ink-muted">Spaces you own or contribute to.</p>
        </div>
        <button
          type="button"
          onClick={() => {
            setOpen(true);
            setErr(null);
          }}
          className="rounded-lg bg-brand px-4 py-2 text-sm font-semibold text-white shadow hover:opacity-95"
        >
          New project
        </button>
      </div>

      {q.isLoading && (
        <p className="mt-10 text-center text-ink-muted" role="status">
          Loading projects…
        </p>
      )}
      {q.isError && (
        <p className="mt-10 text-center text-danger" role="alert">
          {q.error instanceof Error ? q.error.message : "Failed to load projects"}
        </p>
      )}
      {q.isSuccess && q.data.projects.length === 0 && (
        <div
          className="mt-10 rounded-2xl border border-dashed border-stone-300 bg-surface p-10 text-center dark:border-stone-600"
          role="status"
        >
          <p className="font-medium text-ink">No projects yet</p>
          <p className="mt-1 text-sm text-ink-muted">Create your first project to add tasks.</p>
          <button
            type="button"
            onClick={() => setOpen(true)}
            className="mt-4 rounded-lg bg-brand px-4 py-2 text-sm font-semibold text-white"
          >
            Create project
          </button>
        </div>
      )}
      {q.isSuccess && q.data.projects.length > 0 && (
        <>
          <ul className="mt-8 grid gap-4 sm:grid-cols-2">
            {q.data.projects.map((p) => (
              <li key={p.id}>
                <Link
                  to={`/projects/${p.id}`}
                  className="block rounded-xl border border-stone-200 bg-surface p-4 shadow-sm transition hover:border-brand/40 hover:shadow-card dark:border-stone-700"
                >
                  <h2 className="font-semibold text-ink">{p.name}</h2>
                  {p.description && (
                    <p className="mt-1 line-clamp-2 text-sm text-ink-muted">{p.description}</p>
                  )}
                </Link>
              </li>
            ))}
          </ul>
          {typeof q.data.total === "number" && q.data.total > PAGE_SIZE && (
            <div className="mt-6 flex flex-wrap items-center justify-center gap-3 text-sm text-ink-muted">
              <button
                type="button"
                disabled={page <= 1}
                className="rounded-lg border border-stone-300 px-3 py-1.5 font-medium disabled:opacity-40 dark:border-stone-600"
                onClick={() => setPage((p) => Math.max(1, p - 1))}
              >
                Previous
              </button>
              <span>
                Page {page} of {Math.max(1, Math.ceil(q.data.total / PAGE_SIZE))} ({q.data.total}{" "}
                total)
              </span>
              <button
                type="button"
                disabled={page >= Math.ceil(q.data.total / PAGE_SIZE)}
                className="rounded-lg border border-stone-300 px-3 py-1.5 font-medium disabled:opacity-40 dark:border-stone-600"
                onClick={() => setPage((p) => p + 1)}
              >
                Next
              </button>
            </div>
          )}
        </>
      )}

      {open && (
        <div className="fixed inset-0 z-50 flex items-end justify-center bg-black/40 p-4 sm:items-center">
          <div
            className="w-full max-w-md rounded-2xl border border-stone-200 bg-surface p-6 shadow-card dark:border-stone-700"
            role="dialog"
            aria-modal="true"
            aria-labelledby="new-project-title"
          >
            <h2 id="new-project-title" className="text-lg font-semibold text-ink">
              New project
            </h2>
            <form
              className="mt-4 space-y-3"
              onSubmit={(e) => {
                e.preventDefault();
                if (!name.trim()) {
                  setErr("Name is required");
                  return;
                }
                create.mutate();
              }}
            >
              <div>
                <label className="text-sm font-medium text-ink">Name</label>
                <input
                  className="mt-1 w-full rounded-lg border border-stone-300 px-3 py-2 dark:border-stone-600 dark:bg-stone-900"
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  autoFocus
                />
              </div>
              <div>
                <label className="text-sm font-medium text-ink">Description (optional)</label>
                <textarea
                  className="mt-1 w-full rounded-lg border border-stone-300 px-3 py-2 dark:border-stone-600 dark:bg-stone-900"
                  rows={3}
                  value={desc}
                  onChange={(e) => setDesc(e.target.value)}
                />
              </div>
              {err && (
                <p className="text-sm text-danger" role="alert">
                  {err}
                </p>
              )}
              <div className="flex justify-end gap-2 pt-2">
                <button
                  type="button"
                  className="rounded-lg px-3 py-2 text-sm font-medium text-ink-muted hover:bg-surface-muted"
                  onClick={() => setOpen(false)}
                >
                  Cancel
                </button>
                <button
                  type="submit"
                  disabled={create.isPending}
                  className="rounded-lg bg-brand px-4 py-2 text-sm font-semibold text-white disabled:opacity-60"
                >
                  {create.isPending ? "Creating…" : "Create"}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
}

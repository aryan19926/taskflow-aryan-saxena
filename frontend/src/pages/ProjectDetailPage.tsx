import { useMemo, useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  deleteProject,
  deleteTask,
  getProject,
  listTasks,
  patchTask,
  createTask,
  ApiError,
} from "@/api/client";
import { useAuth } from "@/auth/AuthProvider";
import { TaskBoard } from "@/components/TaskBoard";
import type { Task } from "@/types";
import clsx from "clsx";

const STATUSES: Task["status"][] = ["todo", "in_progress", "done"];

export function ProjectDetailPage() {
  const { id = "" } = useParams();
  const nav = useNavigate();
  const { user } = useAuth();
  const qc = useQueryClient();
  const [statusFilter, setStatusFilter] = useState<string>("");
  const [assigneeFilter, setAssigneeFilter] = useState<string>("");
  const [panel, setPanel] = useState<Task | "new" | null>(null);
  const [taskView, setTaskView] = useState<"board" | "list">("board");

  const tasksQueryKey = useMemo(
    () => ["tasks", id, statusFilter, assigneeFilter] as const,
    [id, statusFilter, assigneeFilter],
  );

  const projectQ = useQuery({
    queryKey: ["project", id],
    queryFn: () => getProject(id),
    enabled: !!id,
  });

  const tasksQ = useQuery({
    queryKey: tasksQueryKey,
    queryFn: () =>
      listTasks(id, {
        status: statusFilter || undefined,
        assignee: assigneeFilter || undefined,
      }),
    enabled: !!id,
  });

  const assigneeOptions = useMemo(() => {
    const set = new Set<string>();
    if (user?.id) set.add(user.id);
    const list = tasksQ.data?.tasks ?? projectQ.data?.tasks ?? [];
    for (const t of list) {
      if (t.assignee_id) set.add(t.assignee_id);
    }
    return Array.from(set);
  }, [tasksQ.data?.tasks, projectQ.data?.tasks, user?.id]);

  const delProject = useMutation({
    mutationFn: () => deleteProject(id),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ["projects"] });
      nav("/projects", { replace: true });
    },
  });

  const patchStatus = useMutation({
    mutationFn: ({ taskId, status }: { taskId: string; status: Task["status"] }) =>
      patchTask(taskId, { status }),
    onMutate: async ({ taskId, status }) => {
      await qc.cancelQueries({ queryKey: tasksQueryKey });
      const previous = qc.getQueryData<{ tasks: Task[] }>(tasksQueryKey);
      qc.setQueryData<{ tasks: Task[] }>(tasksQueryKey, (old) => {
        if (!old) return old;
        return {
          ...old,
          tasks: old.tasks.map((t) => (t.id === taskId ? { ...t, status } : t)),
        };
      });
      return { previous };
    },
    onError: (_err, _v, ctx) => {
      if (ctx?.previous !== undefined) {
        qc.setQueryData(tasksQueryKey, ctx.previous);
      }
    },
    onSettled: () => {
      void qc.invalidateQueries({ queryKey: ["tasks", id] });
      void qc.invalidateQueries({ queryKey: ["project", id] });
    },
  });

  const isOwner = projectQ.data && user && projectQ.data.owner_id === user.id;

  if (projectQ.isLoading) {
    return (
      <div className="mx-auto max-w-6xl px-4 py-10 text-center text-ink-muted" role="status">
        Loading project…
      </div>
    );
  }
  if (projectQ.isError || !projectQ.data) {
    return (
      <div className="mx-auto max-w-6xl px-4 py-10 text-center text-danger" role="alert">
        {projectQ.error instanceof Error ? projectQ.error.message : "Project not found"}
      </div>
    );
  }

  const proj = projectQ.data;
  const tasks = tasksQ.data?.tasks ?? [];

  return (
    <div className="mx-auto max-w-6xl px-4 py-8 sm:px-6">
      <div className="flex flex-col gap-4 border-b border-stone-200 pb-6 dark:border-stone-700 sm:flex-row sm:items-start sm:justify-between">
        <div>
          <Link
            to="/projects"
            className="text-sm font-medium text-brand hover:underline"
          >
            ← Projects
          </Link>
          <h1 className="mt-2 text-2xl font-semibold text-ink">{proj.name}</h1>
          {proj.description && (
            <p className="mt-1 text-sm text-ink-muted">{proj.description}</p>
          )}
        </div>
        {isOwner && (
          <div className="flex flex-wrap gap-2">
            <button
              type="button"
              onClick={() => {
                if (window.confirm("Delete this project and all its tasks?")) delProject.mutate();
              }}
              className="rounded-lg border border-red-200 px-3 py-1.5 text-sm font-medium text-danger hover:bg-red-50 dark:border-red-900/50 dark:hover:bg-red-950/40"
            >
              Delete project
            </button>
          </div>
        )}
      </div>

      <div className="mt-6 flex flex-col gap-3 sm:flex-row sm:flex-wrap sm:items-end sm:justify-between">
        <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
          <label className="text-sm text-ink-muted">
            Status
            <select
              className="ml-2 rounded-lg border border-stone-300 bg-white px-2 py-1.5 text-sm dark:border-stone-600 dark:bg-stone-900"
              value={statusFilter}
              onChange={(e) => setStatusFilter(e.target.value)}
            >
              <option value="">All</option>
              <option value="todo">To do</option>
              <option value="in_progress">In progress</option>
              <option value="done">Done</option>
            </select>
          </label>
          <label className="text-sm text-ink-muted">
            Assignee
            <select
              className="ml-2 rounded-lg border border-stone-300 bg-white px-2 py-1.5 text-sm dark:border-stone-600 dark:bg-stone-900"
              value={assigneeFilter}
              onChange={(e) => setAssigneeFilter(e.target.value)}
            >
              <option value="">All</option>
              {assigneeOptions.map((aid) => (
                <option key={aid} value={aid}>
                  {aid === user?.id ? "Me" : `${aid.slice(0, 8)}…`}
                </option>
              ))}
            </select>
          </label>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <span className="text-xs text-ink-muted sm:mr-1">View</span>
          <button
            type="button"
            onClick={() => setTaskView("board")}
            className={clsx(
              "rounded-lg px-3 py-1.5 text-sm font-medium",
              taskView === "board"
                ? "bg-brand text-white"
                : "border border-stone-300 text-ink-muted hover:bg-surface-muted dark:border-stone-600",
            )}
          >
            Board
          </button>
          <button
            type="button"
            onClick={() => setTaskView("list")}
            className={clsx(
              "rounded-lg px-3 py-1.5 text-sm font-medium",
              taskView === "list"
                ? "bg-brand text-white"
                : "border border-stone-300 text-ink-muted hover:bg-surface-muted dark:border-stone-600",
            )}
          >
            List
          </button>
          <button
            type="button"
            onClick={() => setPanel("new")}
            className="rounded-lg bg-brand px-4 py-2 text-sm font-semibold text-white shadow hover:opacity-95"
          >
            Add task
          </button>
        </div>
      </div>

      {tasksQ.isLoading && (
        <p className="mt-8 text-center text-ink-muted" role="status">
          Loading tasks…
        </p>
      )}
      {tasksQ.isError && (
        <p className="mt-8 text-center text-danger" role="alert">
          {tasksQ.error instanceof Error ? tasksQ.error.message : "Failed to load tasks"}
        </p>
      )}
      {tasksQ.isSuccess && tasks.length === 0 && (
        <div
          className="mt-8 rounded-2xl border border-dashed border-stone-300 bg-surface p-8 text-center dark:border-stone-600"
          role="status"
        >
          <p className="font-medium text-ink">No tasks match</p>
          <p className="mt-1 text-sm text-ink-muted">Try clearing filters or add a task.</p>
        </div>
      )}
      {tasks.length > 0 && taskView === "board" && (
        <TaskBoard
          tasks={tasks}
          onStatusChange={(taskId, status) =>
            patchStatus.mutate({ taskId, status })
          }
          onEdit={(t) => setPanel(t)}
        />
      )}
      {tasks.length > 0 && taskView === "list" && (
        <ul className="mt-6 space-y-3">
          {tasks.map((t) => (
            <li
              key={t.id}
              className="flex flex-col gap-3 rounded-xl border border-stone-200 bg-surface p-4 shadow-sm dark:border-stone-700 sm:flex-row sm:items-center sm:justify-between"
            >
              <div>
                <button
                  type="button"
                  onClick={() => setPanel(t)}
                  className="text-left font-medium text-ink hover:underline"
                >
                  {t.title}
                </button>
                <div className="mt-1 flex flex-wrap gap-2 text-xs text-ink-muted">
                  <span
                    className={clsx(
                      "rounded-full px-2 py-0.5",
                      t.priority === "high" && "bg-red-100 text-red-800 dark:bg-red-950/60 dark:text-red-200",
                      t.priority === "medium" &&
                        "bg-amber-100 text-amber-900 dark:bg-amber-950/50 dark:text-amber-100",
                      t.priority === "low" &&
                        "bg-stone-100 text-stone-700 dark:bg-stone-800 dark:text-stone-200",
                    )}
                  >
                    {t.priority}
                  </span>
                  {t.due_date && <span>Due {t.due_date}</span>}
                </div>
              </div>
              <div className="flex flex-wrap items-center gap-2">
                <label className="text-xs text-ink-muted">
                  Status
                  <select
                    className="ml-1 rounded border border-stone-300 bg-white px-2 py-1 text-sm text-ink dark:border-stone-600 dark:bg-stone-900"
                    value={t.status}
                    disabled={patchStatus.isPending}
                    onChange={(e) =>
                      patchStatus.mutate({
                        taskId: t.id,
                        status: e.target.value as Task["status"],
                      })
                    }
                  >
                    {STATUSES.map((s) => (
                      <option key={s} value={s}>
                        {s.replace("_", " ")}
                      </option>
                    ))}
                  </select>
                </label>
                <button
                  type="button"
                  className="text-sm font-medium text-brand hover:underline"
                  onClick={() => setPanel(t)}
                >
                  Edit
                </button>
              </div>
            </li>
          ))}
        </ul>
      )}

      {panel && (
        <TaskPanel
          projectId={id}
          task={panel === "new" ? null : panel}
          userId={user?.id ?? ""}
          assigneeOptions={assigneeOptions}
          onClose={() => setPanel(null)}
          onSaved={() => {
            setPanel(null);
            void qc.invalidateQueries({ queryKey: ["tasks", id] });
            void qc.invalidateQueries({ queryKey: ["project", id] });
            void qc.invalidateQueries({ queryKey: ["projects"] });
          }}
          onDelete={
            panel !== "new" && (isOwner || panel.creator_id === user?.id)
              ? async () => {
                  try {
                    await deleteTask(panel.id);
                    setPanel(null);
                    void qc.invalidateQueries({ queryKey: ["tasks", id] });
                    void qc.invalidateQueries({ queryKey: ["project", id] });
                  } catch (e) {
                    alert(e instanceof ApiError ? e.message : "Delete failed");
                  }
                }
              : undefined
          }
        />
      )}
    </div>
  );
}

function TaskPanel({
  projectId,
  task,
  userId,
  assigneeOptions,
  onClose,
  onSaved,
  onDelete,
}: {
  projectId: string;
  task: Task | null;
  userId: string;
  assigneeOptions: string[];
  onClose: () => void;
  onSaved: () => void;
  onDelete?: () => void | Promise<void>;
}) {
  const [title, setTitle] = useState(task?.title ?? "");
  const [description, setDescription] = useState(task?.description ?? "");
  const [status, setStatus] = useState<Task["status"]>(task?.status ?? "todo");
  const [priority, setPriority] = useState<Task["priority"]>(task?.priority ?? "medium");
  const [assignee, setAssignee] = useState<string>(task?.assignee_id ?? "");
  const [due, setDue] = useState(task?.due_date ?? "");
  const [err, setErr] = useState<string | null>(null);

  const save = useMutation({
    mutationFn: async () => {
      if (!title.trim()) throw new Error("Title required");
      if (task) {
        const body: Record<string, unknown> = {
          title: title.trim(),
          description: description || null,
          status,
          priority,
          due_date: due || null,
        };
        if (assignee) body.assignee_id = assignee;
        else body.assignee_id = null;
        await patchTask(task.id, body);
      } else {
        await createTask(projectId, {
          title: title.trim(),
          description: description || undefined,
          status,
          priority,
          assignee_id: assignee || undefined,
          due_date: due || undefined,
        });
      }
    },
    onSuccess: () => {
      setErr(null);
      onSaved();
    },
    onError: (e: unknown) => {
      setErr(e instanceof Error ? e.message : "Save failed");
    },
  });

  return (
    <div className="fixed inset-0 z-50 flex items-end justify-center bg-black/40 p-4 sm:items-center">
      <div
        className="max-h-[90vh] w-full max-w-lg overflow-y-auto rounded-2xl border border-stone-200 bg-surface p-6 shadow-card dark:border-stone-700"
        role="dialog"
        aria-modal="true"
      >
        <h2 className="text-lg font-semibold text-ink">{task ? "Edit task" : "New task"}</h2>
        <div className="mt-4 space-y-3">
          <div>
            <label className="text-sm font-medium text-ink">Title</label>
            <input
              className="mt-1 w-full rounded-lg border border-stone-300 px-3 py-2 dark:border-stone-600 dark:bg-stone-900"
              value={title}
              onChange={(e) => setTitle(e.target.value)}
            />
          </div>
          <div>
            <label className="text-sm font-medium text-ink">Description</label>
            <textarea
              className="mt-1 w-full rounded-lg border border-stone-300 px-3 py-2 dark:border-stone-600 dark:bg-stone-900"
              rows={3}
              value={description}
              onChange={(e) => setDescription(e.target.value)}
            />
          </div>
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <div>
              <label className="text-sm font-medium text-ink">Status</label>
              <select
                className="mt-1 w-full rounded-lg border border-stone-300 px-3 py-2 dark:border-stone-600 dark:bg-stone-900"
                value={status}
                onChange={(e) => setStatus(e.target.value as Task["status"])}
              >
                <option value="todo">To do</option>
                <option value="in_progress">In progress</option>
                <option value="done">Done</option>
              </select>
            </div>
            <div>
              <label className="text-sm font-medium text-ink">Priority</label>
              <select
                className="mt-1 w-full rounded-lg border border-stone-300 px-3 py-2 dark:border-stone-600 dark:bg-stone-900"
                value={priority}
                onChange={(e) => setPriority(e.target.value as Task["priority"])}
              >
                <option value="low">Low</option>
                <option value="medium">Medium</option>
                <option value="high">High</option>
              </select>
            </div>
          </div>
          <div>
            <label className="text-sm font-medium text-ink">Assignee</label>
            <select
              className="mt-1 w-full rounded-lg border border-stone-300 px-3 py-2 dark:border-stone-600 dark:bg-stone-900"
              value={assignee}
              onChange={(e) => setAssignee(e.target.value)}
            >
              <option value="">Unassigned</option>
              {userId && (
                <option value={userId}>
                  Me ({userId.slice(0, 8)}…)
                </option>
              )}
              {assigneeOptions
                .filter((a) => a !== userId)
                .map((a) => (
                  <option key={a} value={a}>
                    {a.slice(0, 8)}…
                  </option>
                ))}
            </select>
          </div>
          <div>
            <label className="text-sm font-medium text-ink">Due date</label>
            <input
              type="date"
              className="mt-1 w-full rounded-lg border border-stone-300 px-3 py-2 dark:border-stone-600 dark:bg-stone-900"
              value={due ?? ""}
              onChange={(e) => setDue(e.target.value)}
            />
          </div>
        </div>
        {err && (
          <p className="mt-3 text-sm text-danger" role="alert">
            {err}
          </p>
        )}
        <div className="mt-6 flex flex-wrap justify-between gap-2">
          <div>
            {onDelete && (
              <button
                type="button"
                className="rounded-lg px-3 py-2 text-sm font-medium text-danger hover:bg-red-50 dark:hover:bg-red-950/30"
                onClick={() => void onDelete()}
              >
                Delete
              </button>
            )}
          </div>
          <div className="flex gap-2">
            <button
              type="button"
              className="rounded-lg px-3 py-2 text-sm font-medium text-ink-muted hover:bg-surface-muted"
              onClick={onClose}
            >
              Cancel
            </button>
            <button
              type="button"
              disabled={save.isPending}
              className="rounded-lg bg-brand px-4 py-2 text-sm font-semibold text-white disabled:opacity-60"
              onClick={() => save.mutate()}
            >
              {save.isPending ? "Saving…" : "Save"}
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}

import type { AuthResponse, Project, Task, ValidationErrorBody } from "@/types";

const rawBase = import.meta.env.VITE_API_URL ?? "http://localhost:8080";
export const API_BASE = rawBase.replace(/\/$/, "");

const TOKEN_KEY = "taskflow_token";
const USER_KEY = "taskflow_user";

export function getToken(): string | null {
  return localStorage.getItem(TOKEN_KEY);
}

export function setSession(token: string, user: { id: string; name: string; email: string }) {
  localStorage.setItem(TOKEN_KEY, token);
  localStorage.setItem(USER_KEY, JSON.stringify(user));
}

export function clearSession() {
  localStorage.removeItem(TOKEN_KEY);
  localStorage.removeItem(USER_KEY);
}

export function getStoredUser(): { id: string; name: string; email: string } | null {
  const s = localStorage.getItem(USER_KEY);
  if (!s) return null;
  try {
    return JSON.parse(s) as { id: string; name: string; email: string };
  } catch {
    return null;
  }
}

export class ApiError extends Error {
  status: number;
  body?: ValidationErrorBody;
  constructor(message: string, status: number, body?: ValidationErrorBody) {
    super(message);
    this.status = status;
    this.body = body;
  }
}

async function parseJson<T>(res: Response): Promise<T> {
  const text = await res.text();
  if (!text) return {} as T;
  return JSON.parse(text) as T;
}

export async function apiFetch<T>(
  path: string,
  opts: RequestInit & { token?: string | null } = {},
): Promise<T> {
  const headers = new Headers(opts.headers);
  headers.set("Accept", "application/json");
  const token = opts.token ?? getToken();
  if (token) headers.set("Authorization", `Bearer ${token}`);
  if (opts.body && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }
  const res = await fetch(`${API_BASE}${path}`, { ...opts, headers });
  const data = (await parseJson<Record<string, unknown>>(res).catch(() => ({}))) as Record<
    string,
    unknown
  >;
  if (!res.ok) {
    const errStr = typeof data["error"] === "string" ? data["error"] : undefined;
    const msg =
      errStr ??
      (res.status === 401
        ? "unauthorized"
        : "request failed");
    const body: ValidationErrorBody = {
      error: msg,
      fields:
        data["fields"] && typeof data["fields"] === "object" && data["fields"] !== null
          ? (data["fields"] as Record<string, string>)
          : undefined,
    };
    throw new ApiError(msg, res.status, body);
  }
  return data as T;
}

export async function register(body: {
  name: string;
  email: string;
  password: string;
}): Promise<AuthResponse> {
  return apiFetch<AuthResponse>("/auth/register", {
    method: "POST",
    body: JSON.stringify(body),
    token: null,
  });
}

export async function login(body: { email: string; password: string }): Promise<AuthResponse> {
  return apiFetch<AuthResponse>("/auth/login", {
    method: "POST",
    body: JSON.stringify(body),
    token: null,
  });
}

export type ProjectListResponse = {
  projects: Project[];
  page?: number;
  limit?: number;
  total?: number;
};

export async function listProjects(q?: { page?: number; limit?: number }): Promise<ProjectListResponse> {
  const p = new URLSearchParams();
  if (q?.page != null) p.set("page", String(q.page));
  if (q?.limit != null) p.set("limit", String(q.limit));
  const qs = p.toString();
  return apiFetch(`/projects${qs ? `?${qs}` : ""}`);
}

export async function createProject(body: { name: string; description?: string }): Promise<Project> {
  return apiFetch("/projects", { method: "POST", body: JSON.stringify(body) });
}

export async function getProject(id: string): Promise<Project & { tasks: Task[] }> {
  return apiFetch(`/projects/${id}`);
}

export async function updateProject(
  id: string,
  body: { name?: string; description?: string },
): Promise<Project> {
  return apiFetch(`/projects/${id}`, { method: "PATCH", body: JSON.stringify(body) });
}

export async function deleteProject(id: string): Promise<void> {
  await apiFetch(`/projects/${id}`, { method: "DELETE" });
}

export type TaskListResponse = {
  tasks: Task[];
  page?: number;
  limit?: number;
  total?: number;
};

export async function listTasks(
  projectId: string,
  q?: { status?: string; assignee?: string; page?: number; limit?: number },
): Promise<TaskListResponse> {
  const p = new URLSearchParams();
  if (q?.status) p.set("status", q.status);
  if (q?.assignee) p.set("assignee", q.assignee);
  if (q?.page != null) p.set("page", String(q.page));
  if (q?.limit != null) p.set("limit", String(q.limit));
  const qs = p.toString();
  return apiFetch(`/projects/${projectId}/tasks${qs ? `?${qs}` : ""}`);
}

export async function createTask(
  projectId: string,
  body: {
    title: string;
    description?: string;
    status?: string;
    priority?: string;
    assignee_id?: string | null;
    due_date?: string | null;
  },
): Promise<Task> {
  return apiFetch(`/projects/${projectId}/tasks`, {
    method: "POST",
    body: JSON.stringify(body),
  });
}

export async function patchTask(
  id: string,
  body: Record<string, unknown>,
): Promise<Task> {
  return apiFetch(`/tasks/${id}`, { method: "PATCH", body: JSON.stringify(body) });
}

export async function deleteTask(id: string): Promise<void> {
  await apiFetch(`/tasks/${id}`, { method: "DELETE" });
}

export type User = {
  id: string;
  name: string;
  email: string;
  created_at?: string;
};

export type Project = {
  id: string;
  name: string;
  description?: string;
  owner_id: string;
  created_at: string;
};

export type Task = {
  id: string;
  title: string;
  description?: string;
  status: "todo" | "in_progress" | "done";
  priority: "low" | "medium" | "high";
  project_id: string;
  assignee_id: string | null;
  creator_id: string;
  due_date?: string | null;
  created_at: string;
  updated_at: string;
};

export type AuthResponse = {
  token: string;
  user: User;
};

export type ValidationErrorBody = {
  error: string;
  fields?: Record<string, string>;
};

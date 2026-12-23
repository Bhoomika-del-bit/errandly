// Typed client for the Go API.
export const API_URL = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";

// Until sign-in exists, the app acts as these seeded demo users.
export const DEMO_CUSTOMER_ID = "00000000-0000-0000-0000-000000000001";
export const DEMO_RUNNER_ID = "00000000-0000-0000-0000-000000000002";

export type Status = "posted" | "accepted" | "in_progress" | "proof_uploaded" | "completed" | "cancelled";

export type FieldType = "text" | "textarea" | "phone" | "number" | "select" | "checkbox" | "datetime";

export interface Field {
  key: string;
  label: string;
  type: FieldType;
  required?: boolean;
  options?: string[];
  help?: string;
  min?: number;
  max?: number;
}

export interface Category {
  slug: string;
  name: string;
  description: string;
  min_trust_tier: 0 | 1 | 2;
  proof_type: "photo" | "receipt" | "video";
  fields: Field[];
}

export interface Runner {
  id: string;
  name: string;
  city: string | null;
  trust_tier: 0 | 1 | 2;
  gender: string | null;
  is_verified: boolean;
}

export type Details = Record<string, string | number | boolean>;

// What the AI assistant understood from a free-text request.
export interface AssistResult {
  draft: {
    category: string;
    title: string;
    description: string;
    area: string;
    area_label: string;
    address: string;
    deadline: string; // "YYYY-MM-DDTHH:MM" in IST, or ""
    budget_rupees: number | null;
    women_runner_only: boolean;
    details: Details;
  };
  missing: { key: string; label: string }[];
  question: string;
  ready: boolean;
}

export interface Task {
  id: string;
  customer_id: string;
  runner_id: string | null;
  category: string;
  title: string;
  description: string;
  city: string;
  address: string;
  lat: number | null;
  lng: number | null;
  deadline: string | null;
  budget_paise: number;
  status: Status;
  raw_request: string | null;
  details: Details;
  women_runner_only: boolean;
  created_at: string;
  updated_at: string;
  distance_m?: number;
}

export interface TaskEvent {
  id: number;
  from_status: Status | null;
  to_status: Status;
  actor_id: string | null;
  note: string;
  created_at: string;
}

export interface TaskDetail extends Task {
  events: TaskEvent[];
}

export interface CreateTaskInput {
  customer_id: string;
  category: string;
  title: string;
  description: string;
  city: string;
  address: string;
  lat?: number;
  lng?: number;
  deadline?: string;
  budget_paise: number;
  details: Details;
  women_runner_only: boolean;
}

export class ApiError extends Error {
  constructor(
    public status: number,
    message: string,
    public fields: Record<string, string> = {}, // per-field messages from form validation
  ) {
    super(message);
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  let res: Response;
  try {
    res = await fetch(`${API_URL}${path}`, {
      ...init,
      // Only requests with a body need the JSON header; plain GETs then skip the CORS preflight.
      headers: init?.body ? { "Content-Type": "application/json", ...init?.headers } : init?.headers,
      cache: "no-store",
    });
  } catch {
    throw new ApiError(0, `Can't reach the API at ${API_URL}. Start the backend and try again.`);
  }
  const body = await res.json().catch(() => ({}));
  if (!res.ok) throw new ApiError(res.status, body.error ?? `Request failed (${res.status})`, body.fields ?? {});
  return body as T;
}

export const api = {
  listTasks: (params: { status?: string; city?: string } = {}) => {
    const q = new URLSearchParams(Object.entries(params).filter(([, v]) => v) as [string, string][]);
    return request<Task[]>(`/api/tasks?${q}`);
  },
  nearby: (lat: number, lng: number, radiusKm: number, runnerId?: string) =>
    request<Task[]>(
      `/api/tasks/nearby?lat=${lat}&lng=${lng}&radius_km=${radiusKm}${runnerId ? `&runner_id=${runnerId}` : ""}`,
    ),
  listCategories: () => request<Category[]>("/api/categories"),
  assist: (message: string) =>
    request<AssistResult>("/api/assist", { method: "POST", body: JSON.stringify({ message }) }),
  listRunners: () => request<Runner[]>("/api/runners"),
  getTask: (id: string) => request<TaskDetail>(`/api/tasks/${id}`),
  createTask: (input: CreateTaskInput) =>
    request<Task>("/api/tasks", { method: "POST", body: JSON.stringify(input) }),
  updateStatus: (id: string, body: { status: Status; actor_id?: string; runner_id?: string; note?: string }) =>
    request<Task>(`/api/tasks/${id}/status`, { method: "PATCH", body: JSON.stringify(body) }),
};

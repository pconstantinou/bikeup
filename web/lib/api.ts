export type User = { id: string; email: string; created_at?: string };
export type Session = { token: string; user: User };
export type Bike = { id: string; name: string; brand: string; current_miles: number };
export type CatalogItem = { id: string; component: string; miles_frequency: number };
export type MaintenanceEvent = {
  id: string;
  bike_id: string;
  component_id: string;
  component: string;
  miles: number;
  performed_at?: string;
  next_service_miles: number;
};
export type UpcomingItem = {
  component_id: string;
  component: string;
  miles_frequency: number;
  last_service_miles?: number;
  next_service_miles: number;
  current_miles: number;
  miles_remaining: number;
  amount_overdue: number;
  due: boolean;
};

const TOKEN_KEY = "bikeup.token";
const USER_KEY = "bikeup.user";

function migrateLegacySession() {
  if (typeof window === "undefined") return;
  const token = sessionStorage.getItem(TOKEN_KEY);
  const user = sessionStorage.getItem(USER_KEY);
  if (token && !localStorage.getItem(TOKEN_KEY)) {
    localStorage.setItem(TOKEN_KEY, token);
    if (user) localStorage.setItem(USER_KEY, user);
  }
  sessionStorage.removeItem(TOKEN_KEY);
  sessionStorage.removeItem(USER_KEY);
}

export function saveSession(session: Session) {
  migrateLegacySession();
  localStorage.setItem(TOKEN_KEY, session.token);
  localStorage.setItem(USER_KEY, JSON.stringify(session.user));
}

export function clearSession() {
  if (typeof window === "undefined") return;
  localStorage.removeItem(TOKEN_KEY);
  localStorage.removeItem(USER_KEY);
  sessionStorage.removeItem(TOKEN_KEY);
  sessionStorage.removeItem(USER_KEY);
}

export function getToken(): string | null {
  if (typeof window === "undefined") return null;
  migrateLegacySession();
  return localStorage.getItem(TOKEN_KEY);
}

export function getUser(): User | null {
  if (typeof window === "undefined") return null;
  migrateLegacySession();
  const raw = localStorage.getItem(USER_KEY);
  return raw ? (JSON.parse(raw) as User) : null;
}

export async function validateSession(): Promise<boolean> {
  const token = getToken();
  if (!token) return false;
  try {
    const res = await fetch("/api/account", {
      headers: { Authorization: `Bearer ${token}` },
    });
    if (res.status === 401) {
      clearSession();
      return false;
    }
    if (!res.ok) return false;
    const user = (await res.json()) as User;
    saveSession({ token, user });
    return true;
  } catch {
    return false;
  }
}

export async function api<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers);
  headers.set("Content-Type", "application/json");
  const token = getToken();
  if (token) headers.set("Authorization", `Bearer ${token}`);
  const res = await fetch(path, { ...init, headers });
  const data = await res.json().catch(() => ({}));
  if (res.status === 401) {
    clearSession();
    if (typeof window !== "undefined" && !path.startsWith("/api/login") && path !== "/api/accounts") {
      window.location.href = "/login";
    }
  }
  if (!res.ok) {
    throw new Error(data.error || `Request failed (${res.status})`);
  }
  return data as T;
}

export function formatMiles(v?: number | null) {
  if (v === undefined || v === null || Number.isNaN(v)) return "—";
  return v.toLocaleString(undefined, { maximumFractionDigits: 1 });
}

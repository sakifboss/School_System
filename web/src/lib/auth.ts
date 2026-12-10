const TOKEN_KEY = "school_token";
const USER_KEY = "school_user";

export function storedToken(): string | null {
  return sessionStorage.getItem(TOKEN_KEY);
}

export function storedUserRaw(): string | null {
  return sessionStorage.getItem(USER_KEY);
}

export function storedUser<T>(): T | null {
  const raw = sessionStorage.getItem(USER_KEY);
  if (!raw) return null;
  try {
    return JSON.parse(raw) as T;
  } catch {
    return null;
  }
}

export function saveAuth(token: string, user: unknown): void {
  sessionStorage.setItem(TOKEN_KEY, token);
  sessionStorage.setItem(USER_KEY, JSON.stringify(user));
}

export function clearAuth(): void {
  sessionStorage.removeItem(TOKEN_KEY);
  sessionStorage.removeItem(USER_KEY);
}

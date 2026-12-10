export type ApiError = { error?: { message?: string } };

export async function apiRequest<T>(path: string, token?: string, init?: RequestInit): Promise<T> {
  const headers = new Headers(init?.headers);
  if (token) headers.set("Authorization", `Bearer ${token}`);
  const response = await fetch(path, {
    ...init,
    headers,
    cache: "no-store",
  });
  const body = (await response.json()) as T & ApiError;
  if (!response.ok) {
    throw new Error(body.error?.message ?? "Could not load data. Please try again.");
  }
  return body;
}

/**
 * Fetches every page of a list endpoint using its `total` count, for
 * dropdowns that need all records. `path` must not contain page/limit
 * parameters, and `key` is the list field inside `data` (e.g. "students").
 */
export async function fetchAllPages<T>(path: string, token: string | undefined, key: string): Promise<T[]> {
  const pageSize = 100;
  const separator = path.includes("?") ? "&" : "?";
  const all: T[] = [];
  for (let page = 1; ; page += 1) {
    const body = await apiRequest<{ data: Record<string, unknown> }>(
      `${path}${separator}page=${page}&limit=${pageSize}`,
      token,
    );
    const items = body.data[key] as T[] | undefined;
    if (!items || items.length === 0) break;
    all.push(...items);
    const total = typeof body.data.total === "number" ? body.data.total : undefined;
    if (total !== undefined ? all.length >= total : items.length < pageSize) break;
  }
  return all;
}

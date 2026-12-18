import { queryOptions, useQuery, type QueryClient } from "@tanstack/react-query";
import { z } from "zod";
import { apiClient, ApiError } from "@/lib/api-client";

const sessionSchema = z.object({
  user: z.object({ id: z.number().int().positive(), name: z.string(), email: z.string() }),
});
export type AuthSession = z.infer<typeof sessionSchema>;
type Credentials = { email: string; password: string };
const sessionKey = ["auth", "session"] as const;

const parseSession = (user: unknown) => sessionSchema.parse({ user });

export const authClient = {
  register: (input: Credentials & { name: string }) => apiClient("/api/auth/register", parseSession, {
    method: "POST", body: JSON.stringify(input),
  }),
  login: (input: Credentials) => apiClient("/api/auth/login", parseSession, {
    method: "POST", body: JSON.stringify(input),
  }),
  async me(signal?: AbortSignal) {
    try {
      return await apiClient("/api/auth/me", parseSession, { signal });
    } catch (error) {
      if (error instanceof ApiError && error.status === 401 && error.code === "login_required") return null;
      throw error;
    }
  },
  logout: () => apiClient("/api/auth/logout", (data) => z.object({}).parse(data), { method: "POST" }),
};

export const sessionQueryOptions = queryOptions({
  queryKey: sessionKey,
  queryFn: ({ signal }) => authClient.me(signal),
  staleTime: 30_000,
  retry: false,
});

export function useSession() { return useQuery(sessionQueryOptions); }

export async function updateSession(client: QueryClient, session: AuthSession | null) {
  await client.cancelQueries();
  // A changed identity must never inherit the previous user's private cache.
  client.removeQueries({ predicate: (query) => query.queryKey[0] !== "auth" && query.queryKey[0] !== "demo" });
  client.setQueryData(sessionKey, session);
}

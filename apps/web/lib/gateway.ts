import "server-only";
import { env } from "./env";

const OFFLINE = "the demo backend is offline right now; try again later";

// The gateway sits behind a Cloudflare Tunnel; only this worker holds its bearer token.
// When the tunnel hostname is also behind Cloudflare Access, the service token is added.
export async function gateway(path: string, init: RequestInit = {}): Promise<Response> {
  const e = await env();
  const headers = new Headers(init.headers);
  headers.set("Authorization", `Bearer ${e.GATEWAY_TOKEN}`);
  if (init.body) headers.set("Content-Type", "application/json");
  if (e.CF_ACCESS_CLIENT_ID && e.CF_ACCESS_CLIENT_SECRET) {
    headers.set("CF-Access-Client-Id", e.CF_ACCESS_CLIENT_ID);
    headers.set("CF-Access-Client-Secret", e.CF_ACCESS_CLIENT_SECRET);
  }
  try {
    return await fetch(`${e.GATEWAY_URL.replace(/\/$/, "")}${path}`, { ...init, headers });
  } catch (err) {
    // Unreachable host or timed out: answer like any other upstream failure.
    console.error("gateway", path, err);
    return Response.json({ error: OFFLINE }, { status: 503 });
  }
}

export async function gatewayJSON<T>(path: string, init: RequestInit = {}): Promise<{ status: number; data: T }> {
  // Streaming callers use gateway() directly; a JSON call that takes this long has failed.
  const res = await gateway(path, { signal: AbortSignal.timeout(20_000), ...init });
  // A tunnel with nothing behind it answers with an HTML error page, not JSON.
  const data = (await res.json().catch(() => ({ error: res.status >= 500 ? OFFLINE : `gateway returned ${res.status}` }))) as T;
  return { status: res.status, data };
}

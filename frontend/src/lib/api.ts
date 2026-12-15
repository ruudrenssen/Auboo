// Thin client for the Auboo REST API (see docs/api/openapi.yaml).
export const API_BASE = '/api/v1';

export type Health = { status: 'ok'; version: string };

export async function getHealth(fetchFn: typeof fetch = fetch): Promise<Health> {
	const res = await fetchFn(`${API_BASE}/health`);
	if (!res.ok) throw new Error(`Service responded ${res.status}`);
	return res.json();
}

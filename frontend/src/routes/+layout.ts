import { redirect } from '@sveltejs/kit';
import { ApiError, getMe, getSetup, type Listener } from '#lib/api.ts';
import { player } from '#lib/player.svelte.ts';
import { adoptOldPositions, setListener } from '#lib/positions.ts';
import type { LayoutLoad } from './$types';

// Render entirely in the browser: the Web Player is a static app talking to the REST API.
export const ssr = false;

/** Pages that work without a Session. */
const OPEN = ['/setup', '/signin'];

// Every page needs a signed-in Listener. Without one, the Web Player shows
// Setup while no Listener exists yet (ADR 0005), otherwise the sign-in page.
export const load: LayoutLoad = async ({ fetch, url, depends }) => {
	depends('app:me');
	let me: Listener | null = null;
	try {
		me = await getMe(fetch);
	} catch (e) {
		if (!(e instanceof ApiError && e.status === 401)) throw e;
	}
	const path = url.pathname;
	if (me) {
		// Positions are kept per Listener (see positions.ts).
		setListener(me.id);
		player.setListener(me.id);
		adoptOldPositions();
		if (OPEN.includes(path)) redirect(307, '/');
		return { me };
	}
	const { needed } = await getSetup(fetch);
	if (needed && path !== '/setup') redirect(307, '/setup');
	if (!needed && path !== '/signin') {
		const next = path === '/' || path === '/setup' ? '' : `?next=${encodeURIComponent(path + url.search)}`;
		redirect(307, `/signin${next}`);
	}
	return { me };
};

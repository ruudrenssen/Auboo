import { getAudiobook } from '#lib/api.ts';
import { sync } from '#lib/positions.ts';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ params, fetch, parent }) => {
	await parent(); // signed in first
	const book = await getAudiobook(params.id, fetch);
	// Pick up where this Listener left off on any Player, before the page shows "Resume at".
	await sync(book.id);
	return { book };
};

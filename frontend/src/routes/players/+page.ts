import { listPlayers } from '#lib/api.ts';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch, parent, depends }) => {
	await parent(); // signed in first
	depends('app:players');
	return { players: await listPlayers(fetch) };
};

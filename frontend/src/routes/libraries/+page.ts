import { error } from '@sveltejs/kit';
import { listLibraries, listUnlistedLibraries } from '#lib/api.ts';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch, parent, depends }) => {
	const { me } = await parent();
	if (!me?.admin) error(403, 'Only an Admin can manage Libraries');
	depends('app:libraries');
	const [libraries, unlisted] = await Promise.all([listLibraries(fetch), listUnlistedLibraries(fetch)]);
	return { libraries, unlisted };
};

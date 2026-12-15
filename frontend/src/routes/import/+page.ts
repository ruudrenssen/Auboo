import { error } from '@sveltejs/kit';
import { listImports, listLibraries } from '#lib/api.ts';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch, parent, depends }) => {
	const { me } = await parent();
	if (!me?.playlistImport) error(404, 'Not found');
	depends('app:imports');
	const [imports, libraries] = await Promise.all([listImports(fetch), listLibraries(fetch)]);
	return { imports, libraries };
};

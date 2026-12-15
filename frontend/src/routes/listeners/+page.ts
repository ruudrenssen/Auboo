import { error } from '@sveltejs/kit';
import { listListeners } from '#lib/api.ts';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch, parent, depends }) => {
	const { me } = await parent();
	if (!me?.admin) error(403, 'Only an Admin can manage Listeners');
	depends('app:listeners');
	return { listeners: await listListeners(fetch) };
};

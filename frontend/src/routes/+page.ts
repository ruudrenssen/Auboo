import { redirect } from '@sveltejs/kit';
import { listLibraries } from '#lib/api.ts';
import type { PageLoad } from './$types';

// The start page opens the first Library.
export const load: PageLoad = async ({ fetch, parent }) => {
	await parent(); // signed in first
	const libraries = await listLibraries(fetch);
	if (libraries.length > 0) redirect(307, `/library/${libraries[0].id}`);
	return { libraries };
};

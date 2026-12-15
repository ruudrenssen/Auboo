import { redirect } from '@sveltejs/kit';
import { listLibraries } from '#lib/api.ts';
import { browsable } from '#lib/libraries.ts';
import type { PageLoad } from './$types';

// The start page opens the first Library with Audiobooks (or else the first one).
export const load: PageLoad = async ({ fetch, parent }) => {
	await parent(); // signed in first
	const libraries = await listLibraries(fetch);
	const first = browsable(libraries)[0] ?? libraries[0];
	if (first) redirect(307, `/library/${first.id}`);
	return { libraries };
};

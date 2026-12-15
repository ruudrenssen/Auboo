import { getAudiobook } from '#lib/api.ts';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ params, fetch, parent }) => {
	await parent(); // signed in first
	return { book: await getAudiobook(params.id, fetch) };
};

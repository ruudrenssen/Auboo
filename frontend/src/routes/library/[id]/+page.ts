import { error } from '@sveltejs/kit';
import { listAudiobooks, listContinue, listLibraries, listSeries } from '#lib/api.ts';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ params, url, fetch, parent }) => {
	await parent(); // signed in first
	const q = url.searchParams.get('q') ?? '';
	const seriesId = url.searchParams.get('series') ?? '';
	const [libraries, series, page, continuing] = await Promise.all([
		listLibraries(fetch),
		listSeries(params.id, fetch),
		listAudiobooks(params.id, { q, seriesId, limit: 60 }, fetch),
		q || seriesId ? [] : listContinue(fetch).catch(() => [])
	]);
	const library = libraries.find((l) => l.id === params.id);
	if (!library) error(404, 'No such Library');
	return { libraries, library, series, page, q, seriesId, continuing };
};

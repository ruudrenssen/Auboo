import { getAudiobook } from '#lib/api.ts';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ params, fetch }) => ({ book: await getAudiobook(params.id, fetch) });

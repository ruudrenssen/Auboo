import type { Library } from './api.ts';

/**
 * The Libraries to offer for browsing: a Library whose folder holds no
 * Audiobooks is left out, unless it is being scanned or is the one open now.
 * Empty Libraries stay available elsewhere, such as as an Import target.
 */
export function browsable(libraries: Library[], openId?: string): Library[] {
	return libraries.filter((l) => l.audiobookCount > 0 || l.scanning || l.id === openId);
}

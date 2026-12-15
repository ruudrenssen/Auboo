import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';

export default defineConfig({
	plugins: [
		sveltekit({
			compilerOptions: {
				// Force runes mode for the project, except for libraries. Can be removed in svelte 6.
				runes: ({ filename }) =>
					filename.split(/[/\\]/).includes('node_modules') ? undefined : true
			},

			// The Web Player is a static single-page app; Caddy serves it and
			// forwards /api to the service (see ADR 0001).
			adapter: adapter({ fallback: 'index.html' })
		})
	],
	server: {
		// During `npm run dev`, forward API calls to a locally running service.
		proxy: {
			'/api': process.env.AUBOO_API_URL ?? 'http://localhost:8080'
		}
	}
});

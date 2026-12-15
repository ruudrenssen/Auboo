<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { signIn } from '#lib/api.ts';

	let name = $state('');
	let password = $state('');
	let error = $state<string | null>(null);
	let busy = $state(false);

	/** Where to go after signing in: only paths on this site. */
	function next() {
		const n = page.url.searchParams.get('next') ?? '/';
		return n.startsWith('/') && !n.startsWith('//') ? n : '/';
	}

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		busy = true;
		error = null;
		try {
			await signIn(name.trim(), password);
			await goto(next(), { invalidateAll: true });
		} catch (err) {
			error = (err as Error).message;
			password = '';
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head><title>Sign in · Auboo</title></svelte:head>

<div class="narrow">
	<h1>Sign in</h1>
	<form class="card" onsubmit={submit}>
		<label class="field">
			Name
			<!-- svelte-ignore a11y_autofocus -->
			<input bind:value={name} autocomplete="username" autofocus required />
		</label>
		<label class="field">
			Password
			<input type="password" bind:value={password} autocomplete="current-password" required />
		</label>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<button class="button primary" disabled={busy}>Sign in</button>
	</form>
	<p class="muted">Forgot your password? Ask your Admin to set a new one.</p>
</div>

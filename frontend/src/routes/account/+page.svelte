<script lang="ts">
	import { goto } from '$app/navigation';
	import { changePassword, MIN_PASSWORD_LENGTH, signOut } from '#lib/api.ts';
	import { player } from '#lib/player.svelte.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	let current = $state('');
	let next = $state('');
	let repeat = $state('');
	let message = $state<{ ok: boolean; text: string } | null>(null);
	let busy = $state(false);

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		if (next !== repeat) {
			message = { ok: false, text: "The two new passwords don't match." };
			return;
		}
		busy = true;
		message = null;
		try {
			await changePassword(current, next);
			current = next = repeat = '';
			message = { ok: true, text: 'Password changed. Other browsers where you were signed in are signed out.' };
		} catch (err) {
			message = { ok: false, text: (err as Error).message };
		} finally {
			busy = false;
		}
	}

	async function leave() {
		player.close();
		await signOut();
		await goto('/signin', { invalidateAll: true });
	}
</script>

<svelte:head><title>Your account · Auboo</title></svelte:head>

<div class="narrow">
	<h1>{data.me?.name}</h1>
	<p class="muted">{data.me?.admin ? 'Admin' : 'Listener'}</p>
	<p><a href="/players">Your Players</a> · <a href="/pair">Pair a Player</a></p>

	<form class="card" onsubmit={submit}>
		<h2>Change password</h2>
		<label class="field">
			Current password
			<input type="password" bind:value={current} autocomplete="current-password" required />
		</label>
		<label class="field">
			New password
			<input type="password" bind:value={next} autocomplete="new-password" minlength={MIN_PASSWORD_LENGTH} required />
		</label>
		<label class="field">
			New password again
			<input type="password" bind:value={repeat} autocomplete="new-password" minlength={MIN_PASSWORD_LENGTH} required />
		</label>
		{#if message}<p class={message.ok ? 'muted' : 'error'} role="status">{message.text}</p>{/if}
		<button class="button primary" disabled={busy}>Change password</button>
	</form>

	<button class="button" onclick={leave}>Sign out</button>
</div>

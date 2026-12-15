<script lang="ts">
	import { goto } from '$app/navigation';
	import { MIN_PASSWORD_LENGTH, setup } from '#lib/api.ts';

	let name = $state('');
	let password = $state('');
	let repeat = $state('');
	let error = $state<string | null>(null);
	let busy = $state(false);

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		if (password !== repeat) {
			error = "The two passwords don't match.";
			return;
		}
		busy = true;
		error = null;
		try {
			await setup(name.trim(), password);
			await goto('/', { invalidateAll: true });
		} catch (err) {
			error = (err as Error).message;
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head><title>Set up Auboo</title></svelte:head>

<div class="narrow">
	<h1>Welcome to Auboo</h1>
	<p class="muted">
		Create the Admin account first. The Admin adds the other Listeners and decides who sees which
		Library. You'll use this name and password to sign in.
	</p>
	<form class="card" onsubmit={submit}>
		<label class="field">
			Your name
			<input bind:value={name} autocomplete="username" maxlength="40" required />
		</label>
		<label class="field">
			Password
			<input type="password" bind:value={password} autocomplete="new-password" minlength={MIN_PASSWORD_LENGTH} required />
		</label>
		<label class="field">
			Password again
			<input type="password" bind:value={repeat} autocomplete="new-password" minlength={MIN_PASSWORD_LENGTH} required />
		</label>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<button class="button primary" disabled={busy}>Create the Admin</button>
	</form>
</div>

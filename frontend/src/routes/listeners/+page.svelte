<script lang="ts">
	import { invalidate } from '$app/navigation';
	import {
		createListener,
		deleteListener,
		MIN_PASSWORD_LENGTH,
		resetListenerPassword,
		setLibraryAccess,
		setMayImport,
		type Listener,
		type ListenerWithAccess
	} from '#lib/api.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	let name = $state('');
	let password = $state('');
	let admin = $state(false);
	let addError = $state<string | null>(null);
	let busy = $state(false);

	// The Listener whose password is being reset, and the new password.
	let resetting = $state<string | null>(null);
	let newPassword = $state('');
	let rowMessage = $state<{ id: string; ok: boolean; text: string } | null>(null);

	async function add(e: SubmitEvent) {
		e.preventDefault();
		busy = true;
		addError = null;
		try {
			await createListener(name.trim(), password, admin);
			name = password = '';
			admin = false;
			await invalidate('app:listeners');
		} catch (err) {
			addError = (err as Error).message;
		} finally {
			busy = false;
		}
	}

	async function remove(l: Listener) {
		if (!confirm(`Remove ${l.name}? They are signed out everywhere and can't sign in again.`)) return;
		try {
			await deleteListener(l.id);
			await invalidate('app:listeners');
		} catch (err) {
			rowMessage = { id: l.id, ok: false, text: (err as Error).message };
		}
	}

	// Library Access is saved as soon as a box is ticked.
	async function saveAccess(l: ListenerWithAccess, all: boolean, ids: string[]) {
		try {
			await setLibraryAccess(l.id, all, ids);
			await invalidate('app:listeners');
		} catch (err) {
			rowMessage = { id: l.id, ok: false, text: (err as Error).message };
		}
	}

	function toggleLibrary(l: ListenerWithAccess, libraryId: string, on: boolean) {
		const ids = l.libraryIds.filter((id) => id !== libraryId);
		saveAccess(l, l.allLibraries, on ? [...ids, libraryId] : ids);
	}

	async function saveMayImport(l: Listener, on: boolean) {
		try {
			await setMayImport(l.id, on);
			await invalidate('app:listeners');
		} catch (err) {
			rowMessage = { id: l.id, ok: false, text: (err as Error).message };
		}
	}

	async function reset(e: SubmitEvent, l: Listener) {
		e.preventDefault();
		try {
			await resetListenerPassword(l.id, newPassword);
			rowMessage = { id: l.id, ok: true, text: `New password set. ${l.name} is signed out everywhere else.` };
			resetting = null;
			newPassword = '';
		} catch (err) {
			rowMessage = { id: l.id, ok: false, text: (err as Error).message };
		}
	}
</script>

<svelte:head><title>Listeners · Auboo</title></svelte:head>

<h1>Listeners</h1>

<ul class="listeners">
	{#each data.listeners as l (l.id)}
		<li class="card">
			<div class="row">
				<div>
					<strong>{l.name}</strong>
					{#if l.id === data.me?.id}<span class="muted">(you)</span>{/if}
					<div class="muted">{l.admin ? 'Admin' : 'Listener'}</div>
				</div>
				<div class="actions">
					<button
						class="button"
						onclick={() => {
							resetting = resetting === l.id ? null : l.id;
							newPassword = '';
							rowMessage = null;
						}}>Set password</button
					>
					{#if l.id !== data.me?.id}
						<button class="button" onclick={() => remove(l)}>Remove</button>
					{/if}
				</div>
			</div>
			<fieldset class="access">
				<legend>Library Access</legend>
				{#if l.admin}
					<p class="muted">Admins see every Library.</p>
				{:else}
					<label class="check">
						<input
							type="checkbox"
							checked={l.allLibraries}
							onchange={(e) => saveAccess(l, e.currentTarget.checked, l.libraryIds)}
						/>
						All Libraries, including new ones
					</label>
					{#if !l.allLibraries}
						<div class="libraries">
							{#each data.libraries as lib (lib.id)}
								<label class="check">
									<input
										type="checkbox"
										checked={l.libraryIds.includes(lib.id)}
										onchange={(e) => toggleLibrary(l, lib.id, e.currentTarget.checked)}
									/>
									{lib.name}
								</label>
							{:else}
								<p class="muted">There are no Libraries yet.</p>
							{/each}
						</div>
						{#if l.libraryIds.length === 0}
							<p class="muted">{l.name} doesn't see any Library yet.</p>
						{/if}
					{/if}
				{/if}
			</fieldset>
			<fieldset class="access">
				<legend>YouTube Import</legend>
				{#if l.admin}
					<p class="muted">Admins can always import from YouTube.</p>
				{:else}
					<label class="check">
						<input
							type="checkbox"
							checked={l.mayImport}
							onchange={(e) => saveMayImport(l, e.currentTarget.checked)}
						/>
						May import from YouTube, into the Libraries {l.name} sees
					</label>
				{/if}
			</fieldset>
			{#if resetting === l.id}
				<form class="reset" onsubmit={(e) => reset(e, l)}>
					<label class="field">
						New password for {l.name}
						<input type="text" bind:value={newPassword} autocomplete="off" minlength={MIN_PASSWORD_LENGTH} required />
					</label>
					<button class="button primary">Save</button>
				</form>
			{/if}
			{#if rowMessage?.id === l.id}
				<p class={rowMessage.ok ? 'muted' : 'error'} role="status">{rowMessage.text}</p>
			{/if}
		</li>
	{/each}
</ul>

<form class="card add" onsubmit={add}>
	<h2>Add a Listener</h2>
	<p class="muted">
		Give them this name and password. They can change the password on their account page. A new
		Listener sees no Library until you tick some above.
	</p>
	<label class="field">
		Name
		<input bind:value={name} autocomplete="off" maxlength="40" required />
	</label>
	<label class="field">
		Starting password
		<input type="text" bind:value={password} autocomplete="off" minlength={MIN_PASSWORD_LENGTH} required />
	</label>
	<label class="check">
		<input type="checkbox" bind:checked={admin} />
		Admin: sees every Library, manages Listeners and starts Scans
	</label>
	{#if addError}<p class="error" role="alert">{addError}</p>{/if}
	<button class="button primary" disabled={busy}>Add Listener</button>
</form>

<style>
	.listeners {
		list-style: none;
		padding: 0;
		margin: 0 0 1.5rem;
		max-width: 40rem;
	}
	.listeners .card {
		margin-bottom: 0.75rem;
		padding: 1rem;
	}
	.row {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 1rem;
		flex-wrap: wrap;
	}
	.actions {
		display: flex;
		gap: 0.5rem;
	}
	.reset {
		margin-top: 1rem;
		display: flex;
		gap: 0.75rem;
		align-items: end;
		flex-wrap: wrap;
	}
	.reset .field {
		margin: 0;
		flex: 1;
		min-width: 12rem;
	}
	.add {
		max-width: 40rem;
	}
	.access {
		border: none;
		border-top: 1px solid var(--line);
		margin: 1rem 0 0;
		padding: 0.75rem 0 0;
	}
	.access legend {
		font-size: 0.85rem;
		color: var(--muted);
		padding: 0 0.5rem 0 0;
	}
	.access .check {
		margin-bottom: 0.4rem;
	}
	.access p {
		margin: 0.25rem 0 0;
	}
	.libraries {
		display: flex;
		flex-wrap: wrap;
		gap: 0 1.25rem;
		padding-left: 1.6rem;
	}
</style>

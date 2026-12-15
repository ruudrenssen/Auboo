<script lang="ts">
	import { goto, invalidate } from '$app/navigation';
	import { removePlayer, renamePlayer, type PlayerEntry } from '#lib/api.ts';
	import { player } from '#lib/player.svelte.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	let renaming = $state<string | null>(null);
	let newName = $state('');
	let message = $state<{ id: string; text: string } | null>(null);

	const kinds = { app: 'App', device: 'Device', browser: 'Web Player' } as const;
	const icons = { app: '📱', device: '📟', browser: '🌐' } as const;

	function ago(iso: string) {
		const s = (Date.now() - new Date(iso).getTime()) / 1000;
		if (s < 120) return 'just now';
		if (s < 3600) return `${Math.round(s / 60)} min ago`;
		if (s < 86400) return `${Math.round(s / 3600)} h ago`;
		const days = Math.round(s / 86400);
		return days === 1 ? 'yesterday' : `${days} days ago`;
	}

	async function remove(p: PlayerEntry) {
		const what = p.kind === 'browser' ? `Sign out ${p.name}?` : `Unpair ${p.name}? It loses access until you pair it again.`;
		if (!confirm(what)) return;
		try {
			await removePlayer(p.id);
			if (p.current) {
				player.close();
				await goto('/signin', { invalidateAll: true });
				return;
			}
			await invalidate('app:players');
		} catch (err) {
			message = { id: p.id, text: (err as Error).message };
		}
	}

	async function rename(e: SubmitEvent, p: PlayerEntry) {
		e.preventDefault();
		try {
			await renamePlayer(p.id, newName.trim());
			renaming = null;
			await invalidate('app:players');
		} catch (err) {
			message = { id: p.id, text: (err as Error).message };
		}
	}
</script>

<svelte:head><title>Your Players · Auboo</title></svelte:head>

<div class="head">
	<h1>Your Players</h1>
	<a class="button primary" href="/pair">Pair a Player</a>
</div>
<p class="muted">Everything that can play with your account. Remove anything you don't recognise.</p>

<ul class="players">
	{#each data.players as p (p.id)}
		<li class="card">
			<div class="row">
				<span class="icon" aria-hidden="true">{icons[p.kind]}</span>
				<div class="what">
					<strong>{p.name}</strong>
					{#if p.current}<span class="tag">This browser</span>{/if}
					<div class="muted">{kinds[p.kind]} · used {ago(p.lastUsedAt)}</div>
				</div>
				<div class="actions">
					{#if p.kind !== 'browser'}
						<button
							class="button"
							onclick={() => {
								renaming = renaming === p.id ? null : p.id;
								newName = p.name;
							}}>Rename</button
						>
					{/if}
					<button class="button" onclick={() => remove(p)}>{p.kind === 'browser' ? 'Sign out' : 'Unpair'}</button>
				</div>
			</div>
			{#if renaming === p.id}
				<form class="rename" onsubmit={(e) => rename(e, p)}>
					<label class="field">
						<span class="visually-hidden">New name</span>
						<input bind:value={newName} maxlength="40" required />
					</label>
					<button class="button primary">Save</button>
				</form>
			{/if}
			{#if message?.id === p.id}<p class="error" role="alert">{message.text}</p>{/if}
		</li>
	{/each}
</ul>

<style>
	.head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 1rem;
		flex-wrap: wrap;
		max-width: 40rem;
	}
	.players {
		list-style: none;
		padding: 0;
		max-width: 40rem;
	}
	.players .card {
		margin-bottom: 0.75rem;
		padding: 1rem;
	}
	.row {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		flex-wrap: wrap;
	}
	.icon {
		font-size: 1.5rem;
	}
	.what {
		flex: 1;
		min-width: 10rem;
	}
	.tag {
		font-size: 0.75rem;
		padding: 0.1rem 0.5rem;
		border-radius: 999px;
		background: var(--accent);
		color: var(--accent-text);
		margin-left: 0.25rem;
	}
	.actions {
		display: flex;
		gap: 0.5rem;
	}
	.rename {
		display: flex;
		gap: 0.75rem;
		margin-top: 0.75rem;
	}
	.rename .field {
		margin: 0;
		flex: 1;
	}
</style>

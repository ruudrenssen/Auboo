<script lang="ts">
	import { page } from '$app/state';
	import { confirmPairing, listWaitingPlayers, type WaitingPlayer } from '#lib/api.ts';

	// A QR code on an App or Device opens /pair?code=…, which fills in the code.
	let code = $state(page.url.searchParams.get('code') ?? '');
	let error = $state<string | null>(null);
	let paired = $state<string | null>(null);
	let busy = $state(false);
	let waiting = $state<WaitingPlayer[]>([]);

	// Devices without a screen show up here while their button is held (ADR 0007).
	$effect(() => {
		let stop = false;
		async function refresh() {
			try {
				waiting = await listWaitingPlayers();
			} catch {
				// try again on the next tick
			}
			if (!stop) timer = setTimeout(refresh, 3000);
		}
		let timer = setTimeout(refresh, 0);
		return () => {
			stop = true;
			clearTimeout(timer);
		};
	});

	async function pair(by: { userCode: string } | { requestId: string }) {
		busy = true;
		error = null;
		paired = null;
		try {
			const res = await confirmPairing(by);
			paired = res.name;
			code = '';
			waiting = waiting.filter((w) => !('requestId' in by) || w.id !== by.requestId);
		} catch (err) {
			error = (err as Error).message;
		} finally {
			busy = false;
		}
	}

	function submit(e: SubmitEvent) {
		e.preventDefault();
		pair({ userCode: code });
	}
</script>

<svelte:head><title>Pair a Player · Auboo</title></svelte:head>

<div class="narrow">
	<h1>Pair a Player</h1>
	<p class="muted">
		Connect an App or Device to your account without typing your password on it. It gets its own
		access, which you can remove at any time under <a href="/players">Your Players</a>.
	</p>

	{#if paired}
		<p class="card done" role="status">✓ <strong>{paired}</strong> is paired. It will be ready in a few seconds.</p>
	{/if}

	<form class="card" onsubmit={submit}>
		<h2>Enter the code it shows</h2>
		<label class="field">
			<span class="visually-hidden">Pairing Code</span>
			<input
				class="code"
				bind:value={code}
				placeholder="ABCD-EFGH"
				autocomplete="off"
				autocapitalize="characters"
				spellcheck="false"
				maxlength="12"
				required
			/>
		</label>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<button class="button primary" disabled={busy}>Pair</button>
	</form>

	<section class="card">
		<h2>Players waiting nearby</h2>
		<p class="muted">For a Device without a screen: hold its button until it blinks, then pick it here.</p>
		{#if waiting.length === 0}
			<p class="muted searching" aria-live="polite">Looking for Devices…</p>
		{:else}
			<ul>
				{#each waiting as w (w.id)}
					<li>
						<span>{w.name}</span>
						<button class="button primary" disabled={busy} onclick={() => pair({ requestId: w.id })}>Pair</button>
					</li>
				{/each}
			</ul>
		{/if}
	</section>
</div>

<style>
	.code {
		font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
		font-size: 1.5rem;
		letter-spacing: 0.15em;
		text-align: center;
		text-transform: uppercase;
	}
	.done {
		border-color: var(--accent);
	}
	ul {
		list-style: none;
		padding: 0;
		margin: 0;
	}
	li {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 1rem;
		padding: 0.5rem 0;
		border-top: 1px solid var(--line);
	}
	.searching {
		animation: pulse 2s ease-in-out infinite;
	}
	@keyframes pulse {
		50% {
			opacity: 0.5;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.searching {
			animation: none;
		}
	}
</style>

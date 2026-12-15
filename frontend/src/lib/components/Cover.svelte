<script lang="ts">
	import { coverUrl } from '#lib/api.ts';

	let { id, title, hasCover, size = 300 }: { id: string; title: string; hasCover: boolean; size?: number } =
		$props();
	let failed = $state(false);

	// A calm colour from the title, for books without a Cover.
	const hue = $derived([...title].reduce((h, c) => (h * 31 + c.charCodeAt(0)) % 360, 7));
</script>

{#if hasCover && !failed}
	<img
		class="cover"
		src={coverUrl(id, size)}
		alt=""
		loading="lazy"
		decoding="async"
		onerror={() => (failed = true)}
	/>
{:else}
	<div class="cover placeholder" style:--hue={hue} aria-hidden="true">
		{#if size >= 150}<span>{title}</span>{/if}
	</div>
{/if}

<style>
	.cover {
		display: block;
		width: 100%;
		aspect-ratio: 1;
		object-fit: cover;
		border-radius: var(--radius);
		background: var(--line);
	}
	.placeholder {
		display: grid;
		place-items: center;
		padding: 12%;
		background: linear-gradient(145deg, hsl(var(--hue) 35% 42%), hsl(calc(var(--hue) + 40) 35% 28%));
		color: #fff;
		font-weight: 600;
		text-align: center;
		overflow: hidden;
	}
	.placeholder span {
		display: -webkit-box;
		-webkit-line-clamp: 4;
		line-clamp: 4;
		-webkit-box-orient: vertical;
		overflow: hidden;
	}
</style>

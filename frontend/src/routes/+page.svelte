<script lang="ts">
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
</script>

{#if data.me?.admin}
	<h1>No Libraries yet</h1>
	<p>
		Put each Library in its own folder inside the audiobook folder you gave the service, for example
		<code>Fiction/</code> and <code>Kids/</code>. They appear here after the next scan.
	</p>
{:else}
	<h1>No Libraries for you yet</h1>
	<p>Ask the administrator to add libraries before you can listen to or import audiobooks.</p>
{/if}

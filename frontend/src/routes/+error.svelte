<script lang="ts">
	import { page } from '$app/state';
</script>

<h1>{page.status === 404 ? 'Not found' : page.status === 401 ? 'Signed out' : page.status === 403 ? 'Not allowed' : 'Something went wrong'}</h1>
<p class="muted">
	{#if page.status === 401}
		You were signed out. <a href="/signin">Sign in again</a>.
	{:else if page.status >= 500 || page.status === 0}
		Can't reach the Auboo service. Check that it is running.
	{:else}
		{page.error?.message}
	{/if}
</p>
<p><a class="button" href="/">Back to the Library</a></p>

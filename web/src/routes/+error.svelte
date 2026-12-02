<script lang="ts">
	import { page } from '$app/state';

	const back = $derived(
		page.params.envId && page.params.id
			? { href: `/environments/${page.params.envId}/applications`, text: 'Back to applications' }
			: { href: '/environments', text: 'Back to environments' }
	);
</script>

<svelte:head>
	<title>{page.status} · Forflow</title>
</svelte:head>

<header>
	<a class="brand" href="/">Forflow</a>
</header>

<main class="panel">
	<div class="grille" aria-hidden="true"></div>
	<h1>{page.status === 404 ? 'Not found' : 'Something went wrong'}</h1>
	<p>{page.error?.message}</p>
	<a href={back.href}>{back.text}</a>
</main>

<style>
	header {
		display: flex;
		align-items: center;
		height: 64px;
		padding: 0 24px;
		border-bottom: 1px solid var(--rule);
		background: var(--panel);
	}

	.brand {
		font-size: 18px;
		font-weight: 600;
		text-decoration: none;
	}

	main {
		display: grid;
		justify-items: start;
		gap: 8px;
		max-width: 640px;
		margin: 40px auto;
		padding: 40px 28px;
	}

	.grille {
		width: 96px;
		height: 48px;
		margin-bottom: 16px;
	}

	h1 {
		font-size: 20px;
		font-weight: 600;
	}

	p {
		color: var(--ink-2);
	}
</style>

<script lang="ts">
	import { afterNavigate } from '$app/navigation';
	import { page } from '$app/state';
	import type { Application, Environment } from '#lib/server/api.ts';
	import type { LayoutProps } from './$types';

	let { data, children }: LayoutProps = $props();

	const env = $derived(page.data.environment as Environment | undefined);
	const apps = $derived((page.data.applications ?? []) as Application[]);
	const base = $derived(`/environments/${env?.id}/applications`);
	const app = $derived(apps.find((a) => a.id === page.params.id));
	const deliveryId = $derived(page.params.deliveryId);
	const onMessages = $derived(!deliveryId && page.url.searchParams.get('tab') === 'messages');
	const onEndpoints = $derived(!deliveryId && !onMessages);
	const endpoint = $derived(page.url.searchParams.get('endpoint'));
	const messagesHref = $derived(
		`${base}/${app?.id}?tab=messages${endpoint ? `&endpoint=${encodeURIComponent(endpoint)}` : ''}`
	);
	const endpointCount = $derived(page.data.endpoints?.length);
	const onKeys = $derived(page.route.id?.endsWith('/api-keys') ?? false);
	const keysHref = $derived(`/environments/${env?.id}/api-keys`);
	const keyCount = $derived(page.data.apiKeys?.length);

	let switchingEnv = $state(false);
	let switching = $state(false);
	afterNavigate(() => (switchingEnv = switching = false));
</script>

{#snippet chevron()}
	<svg
		class="chevron"
		viewBox="0 0 24 24"
		width="16"
		height="16"
		fill="none"
		stroke="currentColor"
		stroke-width="1.5"
		stroke-linecap="round"
		stroke-linejoin="round"
		aria-hidden="true"><path d="m6 9 6 6 6-6" /></svg
	>
{/snippet}

<div class="shell">
	<aside class="rail">
		<a class="brand" href="/">Forflow</a>

		<nav class="rail-nav" aria-label="Main">
			{#if env}
				<div class="scope env-scope">
					<p class="label scope-label" id="env-label">Environment</p>
					<details class="switch" bind:open={switchingEnv}>
						<summary aria-describedby="env-label">
							<span class="switch-name">{env.name}</span>
							{@render chevron()}
						</summary>
						<ul class="switch-list">
							{#each data.environments as e (e.id)}
								<li>
									<a
										class="item"
										href="/environments/{e.id}/applications"
										aria-current={e.id === env.id ? 'true' : undefined}
									>
										<span class="name">{e.name}</span>
										<span class="mono short">{e.id.slice(0, 8)}</span>
									</a>
								</li>
							{/each}
							<li class="all"><a class="item" href="/environments">All environments</a></li>
						</ul>
					</details>

					<ul class="sections env-sections">
						<li>
							<a class="item" href={base} aria-current={app || onKeys ? undefined : 'page'}
								>Applications <span class="count">{apps.length}</span></a
							>
						</li>
						<li>
							<a class="item" href={keysHref} aria-current={onKeys ? 'page' : undefined}
								>API keys
								{#if keyCount !== undefined}<span class="count">{keyCount}</span>{/if}</a
							>
						</li>
					</ul>
				</div>
			{:else}
				<a class="item domain" href="/environments" aria-current="page"
					>Environments <span class="count">{data.environments.length}</span></a
				>
			{/if}

			{#if app}
				<div class="scope">
					<p class="label scope-label" id="scope-label">Application</p>
					<details class="switch" bind:open={switching}>
						<summary aria-describedby="scope-label">
							<span class="switch-name">{app.name}</span>
							{@render chevron()}
						</summary>
						<ul class="switch-list">
							{#each apps as a (a.id)}
								<li>
									<a
										class="item"
										href="{base}/{a.id}"
										aria-current={a.id === app.id ? 'true' : undefined}
									>
										<span class="name">{a.name}</span>
										<span class="mono short">{a.id.slice(0, 8)}</span>
									</a>
								</li>
							{/each}
							<li class="all"><a class="item" href={base}>All applications</a></li>
						</ul>
					</details>

					<ul class="sections">
						<li>
							<a class="item" href="{base}/{app.id}" aria-current={onEndpoints ? 'page' : undefined}
								>Endpoints
								{#if endpointCount !== undefined}<span class="count">{endpointCount}</span>{/if}</a
							>
						</li>
						<li>
							<a
								class="item"
								class:ancestor={deliveryId}
								href={messagesHref}
								aria-current={onMessages ? 'page' : undefined}>Messages</a
							>
						</li>
						{#if deliveryId}
							<li>
								<a class="item sub" href={page.url.pathname + page.url.search} aria-current="page"
									>Delivery <span class="mono short">{deliveryId.slice(0, 8)}</span></a
								>
							</li>
						{/if}
					</ul>
				</div>
			{/if}
		</nav>
	</aside>

	<div class="main-col">
		<nav class="crumbs" aria-label="Breadcrumb">
			<ol>
				{#if env}
					<li><a href="/environments">Environments</a></li>
					{#if app}
						<li><a href={base}>{env.name}</a></li>
						<li><a href="{base}/{app.id}">{app.name}</a></li>
						{#if deliveryId}
							<li><a href={messagesHref}>Messages</a></li>
							<li aria-current="page">
								Delivery <span class="mono">{deliveryId.slice(0, 8)}</span>
							</li>
						{:else}
							<li aria-current="page">{onMessages ? 'Messages' : 'Endpoints'}</li>
						{/if}
					{:else if onKeys}
						<li><a href={base}>{env.name}</a></li>
						<li aria-current="page">API keys</li>
					{:else}
						<li aria-current="page">{env.name}</li>
					{/if}
				{:else}
					<li aria-current="page">Environments</li>
				{/if}
			</ol>
		</nav>

		<main>
			<!-- Remount per application so page state (armed deletes, copy label) never leaks across. -->
			{#key `${page.params.envId}/${page.params.id}`}
				{@render children()}
			{/key}
		</main>
	</div>
</div>

<style>
	.shell {
		display: grid;
		grid-template-columns: 248px minmax(0, 1fr);
		min-height: 100dvh;
	}

	.rail {
		position: sticky;
		top: 0;
		height: 100dvh;
		overflow-y: auto;
		border-right: 1px solid var(--rule);
		background: var(--panel);
	}

	.brand {
		display: flex;
		align-items: center;
		height: 64px;
		padding: 0 24px;
		border-bottom: 1px solid var(--rule);
		font-size: 18px;
		font-weight: 600;
		text-decoration: none;
	}

	.rail-nav {
		display: grid;
		gap: 20px;
		padding: 16px 12px;
	}

	ul {
		margin: 0;
		padding: 0;
		list-style: none;
	}

	.item {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 12px;
		min-height: 36px;
		padding: 0 12px;
		border-radius: var(--radius-s);
		color: var(--ink-2);
		text-decoration: none;
	}

	.item:hover {
		background: var(--panel-sunk);
		color: var(--ink);
	}

	.item[aria-current] {
		background: var(--ground);
		color: var(--ink);
		font-weight: 600;
	}

	.item.ancestor {
		color: var(--ink);
	}

	.sub {
		justify-content: flex-start;
		gap: 8px;
		margin-left: 12px;
	}

	.count {
		color: var(--ink-2);
		font-weight: 400;
		font-variant-numeric: tabular-nums;
	}

	.short {
		color: var(--ink-2);
		font-weight: 400;
	}

	.scope {
		display: grid;
		gap: 8px;
		padding-top: 20px;
		border-top: 1px solid var(--rule-soft);
	}

	.env-scope {
		padding-top: 0;
		border-top: 0;
	}

	.scope-label {
		padding: 0 12px;
	}

	summary {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 8px;
		height: 42px;
		padding: 0 10px 0 12px;
		border: 1px solid var(--field);
		border-radius: var(--radius-s);
		font-weight: 600;
		list-style: none;
		cursor: pointer;
	}

	summary::-webkit-details-marker {
		display: none;
	}

	summary:hover {
		border-color: var(--ink-3);
	}

	.switch-name,
	.name {
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.chevron {
		flex: none;
		color: var(--ink-2);
		transition: transform 120ms ease-out;
	}

	details[open] .chevron {
		transform: rotate(180deg);
	}

	.switch-list {
		max-height: 50vh;
		margin-top: 6px;
		padding: 4px;
		overflow-y: auto;
		border: 1px solid var(--rule);
		border-radius: var(--radius-s);
	}

	.switch-list .item[aria-current] .name {
		font-weight: 600;
	}

	.switch-list .item {
		font-weight: 400;
	}

	.all {
		margin-top: 4px;
		padding-top: 4px;
		border-top: 1px solid var(--rule-soft);
	}

	.sections {
		display: grid;
		gap: 2px;
		margin-top: 8px;
	}

	.crumbs {
		display: flex;
		align-items: center;
		height: 64px;
		padding: 0 max(40px, (100% - 1240px) / 2 + 40px);
		border-bottom: 1px solid var(--rule);
	}

	ol {
		display: flex;
		align-items: center;
		min-width: 0;
		margin: 0;
		padding: 0;
		list-style: none;
		color: var(--ink-2);
	}

	ol li {
		display: flex;
		align-items: center;
		min-width: 0;
		white-space: nowrap;
	}

	ol li + li::before {
		content: '/';
		padding: 0 10px;
		color: var(--grille);
	}

	ol a {
		overflow: hidden;
		text-overflow: ellipsis;
		text-decoration: none;
	}

	ol a:hover {
		color: var(--ink);
		text-decoration: underline;
	}

	ol [aria-current] {
		gap: 6px;
		color: var(--ink);
		font-weight: 600;
	}

	ol [aria-current] .mono {
		font-weight: 400;
	}

	main {
		max-width: 1240px;
		margin-inline: auto;
		padding: 28px 40px 40px;
	}

	@media (max-width: 800px) {
		.shell {
			grid-template-columns: minmax(0, 1fr);
			align-content: start;
		}

		.rail {
			position: static;
			height: auto;
			overflow: visible;
			border-right: 0;
			border-bottom: 1px solid var(--rule);
		}

		.brand {
			height: 56px;
			padding: 0 16px;
		}

		.rail-nav {
			padding: 12px 16px;
		}

		/* Small screens drop the overview links and labels: each switcher lists its All link. */
		.rail-nav:not(:has(.scope)),
		.domain,
		.rail-nav:has(.scope + .scope) .env-sections,
		.scope-label,
		.crumbs {
			display: none;
		}

		.scope {
			padding-top: 0;
			border-top: 0;
		}

		.sections {
			display: flex;
			flex-wrap: wrap;
			gap: 4px;
		}

		.sub {
			margin-left: 0;
		}

		main {
			padding: 16px;
		}
	}
</style>

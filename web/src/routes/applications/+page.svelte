<script lang="ts">
	import { enhance } from '$app/forms';
	import { dateShort } from '#lib/format.ts';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();

	let creating = $state(false);
</script>

<svelte:head>
	<title>Applications · Forflow</title>
</svelte:head>

<section class="panel">
	<header>
		<h1>Applications</h1>
		<p class="meta">An application groups the endpoints that receive your webhooks.</p>
	</header>

	<form
		method="POST"
		action="?/create"
		use:enhance={() => {
			creating = true;
			return async ({ update }) => {
				await update();
				creating = false;
			};
		}}
	>
		<label for="app-name" class="label">New application</label>
		<div class="row">
			<input
				id="app-name"
				class="field"
				name="name"
				required
				maxlength="100"
				autocomplete="off"
				placeholder="billing-service"
				value={form?.name ?? ''}
				aria-invalid={form?.message ? 'true' : undefined}
				aria-describedby={form?.message ? 'app-name-error' : undefined}
			/>
			<button class="btn btn-key" disabled={creating}>Create</button>
		</div>
		{#if form?.message}
			<p id="app-name-error" class="error">{form.message}</p>
		{/if}
	</form>

	{#if data.applications.length}
		<div class="table-wrap">
			<table>
				<thead>
					<tr>
						<th class="label" scope="col">Name</th>
						<th class="label id-col" scope="col">ID</th>
						<th class="label time" scope="col">Created (UTC)</th>
					</tr>
				</thead>
				<tbody>
					{#each data.applications as app (app.id)}
						<tr>
							<td class="name"><a href="/applications/{app.id}">{app.name}</a></td>
							<td class="mono dim id-col" title={app.id}>{app.id.slice(0, 8)}</td>
							<td class="time"
								><time datetime={app.created_at}>{dateShort(app.created_at)}</time></td
							>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	{:else}
		<div class="empty">
			<div class="grille" aria-hidden="true"></div>
			<p>No applications yet. Create the first one above.</p>
		</div>
	{/if}
</section>

<style>
	header {
		padding: 26px 28px;
		border-bottom: 1px solid var(--rule);
	}

	h1 {
		font-size: 30px;
		font-weight: 600;
		line-height: 1.2;
	}

	.meta {
		margin-top: 6px;
		color: var(--ink-2);
	}

	form {
		display: grid;
		gap: 8px;
		padding: 20px 28px;
		border-bottom: 1px solid var(--rule);
	}

	.row {
		display: flex;
		gap: 10px;
		max-width: 560px;
	}

	.table-wrap {
		overflow-x: auto;
	}

	table {
		width: 100%;
		border-collapse: collapse;
	}

	th {
		padding: 12px 28px;
		text-align: left;
		border-bottom: 1px solid var(--rule);
		white-space: nowrap;
	}

	td {
		padding: 15px 28px;
		border-bottom: 1px solid var(--rule-soft);
	}

	tbody tr:last-child td {
		border-bottom: 0;
	}

	tbody tr:hover {
		background: var(--panel-sunk);
	}

	.name a {
		font-weight: 600;
		text-decoration: none;
		overflow-wrap: anywhere;
	}

	.name a:hover {
		text-decoration: underline;
	}

	.dim {
		color: var(--ink-2);
	}

	.time {
		text-align: right;
		white-space: nowrap;
		font-variant-numeric: tabular-nums;
	}

	.empty {
		display: flex;
		align-items: center;
		gap: 20px;
		padding: 32px 28px;
		color: var(--ink-2);
	}

	.empty .grille {
		flex: none;
		width: 72px;
		height: 40px;
	}

	@media (max-width: 800px) {
		header,
		form {
			padding: 16px;
		}

		h1 {
			font-size: 24px;
		}

		.row {
			flex-direction: column;
		}

		th,
		td {
			padding-inline: 16px;
		}

		.id-col {
			display: none;
		}
	}
</style>

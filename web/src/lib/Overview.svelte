<script lang="ts">
	import type { Snippet } from 'svelte';
	import { enhance } from '$app/forms';
	import { dateShort } from '#lib/format.ts';

	type Row = { id: string; name: string; created_at: string };

	type Props = {
		title: string;
		intro: string;
		field: { id: string; label: string; placeholder: string };
		records: Row[];
		href: (id: string) => string;
		empty: string;
		form: { name?: string; message?: string } | null;
		rowAction?: Snippet<[Row]>;
		rowDetail?: Snippet<[Row]>;
		openId?: string | null;
	};

	let {
		title,
		intro,
		field,
		records,
		href,
		empty,
		form,
		rowAction,
		rowDetail,
		openId = null
	}: Props = $props();

	let creating = $state(false);
	const errorId = $derived(`${field.id}-error`);
</script>

<svelte:head>
	<title>{title} · Forflow</title>
</svelte:head>

<section class="panel">
	<header>
		<h1>{title}</h1>
		<p class="meta">{intro}</p>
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
		<label for={field.id} class="label">{field.label}</label>
		<div class="row">
			<input
				id={field.id}
				class="field"
				name="name"
				required
				maxlength="100"
				autocomplete="off"
				placeholder={field.placeholder}
				value={form?.name ?? ''}
				aria-invalid={form?.message ? 'true' : undefined}
				aria-describedby={form?.message ? errorId : undefined}
			/>
			<button class="btn btn-key" disabled={creating}>Create</button>
		</div>
		{#if form?.message}
			<p id={errorId} class="error">{form.message}</p>
		{/if}
	</form>

	{#if records.length}
		<div class="table-wrap">
			<table>
				<thead>
					<tr>
						<th class="label" scope="col">Name</th>
						<th class="label id-col" scope="col">ID</th>
						<th class="label time" scope="col">Created (UTC)</th>
						{#if rowAction}<th scope="col"><span class="sr-only">Actions</span></th>{/if}
					</tr>
				</thead>
				<tbody>
					{#each records as r (r.id)}
						<tr class:open={openId === r.id}>
							<td class="name"><a href={href(r.id)}>{r.name}</a></td>
							<td class="mono dim id-col" title={r.id}>{r.id.slice(0, 8)}</td>
							<td class="time"><time datetime={r.created_at}>{dateShort(r.created_at)}</time></td>
							{#if rowAction}<td class="act">{@render rowAction(r)}</td>{/if}
						</tr>
						{#if rowDetail && openId === r.id}
							<tr class="expand">
								<td colspan="4">{@render rowDetail(r)}</td>
							</tr>
						{/if}
					{/each}
				</tbody>
			</table>
		</div>
	{:else}
		<div class="empty">
			<div class="grille" aria-hidden="true"></div>
			<p>{empty}</p>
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

	.act {
		width: 1%;
		padding-block: 9px;
		text-align: right;
		white-space: nowrap;
	}

	tbody tr.open,
	tbody tr.open:hover,
	tbody tr.expand,
	tbody tr.expand:hover {
		background: var(--panel-sunk);
	}

	tbody tr.open td {
		border-bottom: 0;
	}

	.expand td {
		padding-top: 4px;
		padding-bottom: 24px;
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

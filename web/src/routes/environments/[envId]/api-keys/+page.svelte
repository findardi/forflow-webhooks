<script lang="ts">
	import { tick } from 'svelte';
	import { enhance } from '$app/forms';
	import { dateLong, dateShort } from '#lib/format.ts';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();

	let creating = $state(false);
	const createError = $derived(form && 'field' in form ? form : null);

	let dismissed = $state<string | null>(null);
	const created = $derived(form?.created && form.created.key !== dismissed ? form.created : null);
	let copyLabel = $state('Copy key');

	async function copyKey(key: string) {
		try {
			await navigator.clipboard.writeText(key);
			copyLabel = 'Copied';
		} catch {
			copyLabel = 'Copy failed';
		}
		setTimeout(() => (copyLabel = 'Copy key'), 1500);
	}

	async function dismiss() {
		if (!created) return;
		dismissed = created.key;
		await tick();
		document.getElementById('key-name')?.focus();
	}

	const selectAll = (node: HTMLInputElement) => {
		node.focus();
		node.select();
	};

	let armed = $state<string | null>(null);
	let revoking = $state<string | null>(null);

	async function disarm() {
		const id = armed;
		armed = null;
		await tick();
		document.getElementById(`revoke-${id}`)?.focus();
	}

	const focus = (node: HTMLElement) => node.focus();
</script>

<svelte:window
	onkeydown={(e) => {
		if (e.key === 'Escape' && armed) disarm();
	}}
/>

<svelte:head>
	<title>API keys · {data.environment.name} · Forflow</title>
</svelte:head>

{#snippet icon(name: 'copy' | 'check' | 'trash')}
	<svg
		viewBox="0 0 24 24"
		width="18"
		height="18"
		fill="none"
		stroke="currentColor"
		stroke-width="1.5"
		stroke-linecap="round"
		stroke-linejoin="round"
		aria-hidden="true"
	>
		{#if name === 'copy'}
			<rect x="9" y="9" width="11" height="11" rx="2" />
			<path d="M15 5H7a2 2 0 0 0-2 2v8" />
		{:else if name === 'check'}
			<path d="m5 12.5 4.5 4.5L19 7.5" />
		{:else}
			<path d="M4 7h16M9.5 7V4.5h5V7M6.5 7l1 12.5h9l1-12.5M10 11v5M14 11v5" />
		{/if}
	</svg>
{/snippet}

<section class="panel">
	<header>
		<h1>API keys</h1>
		<p class="meta">
			Keys for {data.environment.name}. Each one expires after the period you choose.
		</p>
	</header>

	<form
		class="create"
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
		<div class="row">
			<div class="cell grow">
				<label for="key-name" class="label">New API key</label>
				<input
					id="key-name"
					class="field"
					name="name"
					required
					maxlength="100"
					autocomplete="off"
					placeholder="billing-backend"
					value={createError?.name ?? ''}
					aria-invalid={createError?.field === 'name' ? 'true' : undefined}
					aria-describedby={createError?.field === 'name' ? 'create-error' : undefined}
				/>
			</div>
			<div class="cell">
				<label for="key-expiry" class="label">Expires after</label>
				<select
					id="key-expiry"
					class="field select"
					name="expires_in"
					required
					value={createError?.expiresIn ?? ''}
					aria-invalid={createError?.field === 'expires' ? 'true' : undefined}
					aria-describedby={createError?.field === 'expires' ? 'create-error' : undefined}
				>
					<option value="" disabled>Choose…</option>
					{#each data.expiries as e (e.value)}
						<option value={e.value}>{e.label}</option>
					{/each}
				</select>
			</div>
			<button class="btn btn-key" disabled={creating}>Create key</button>
		</div>
		{#if createError}
			<p id="create-error" class="error">{createError.message}</p>
		{/if}
	</form>

	{#if created}
		<section class="strip" aria-labelledby="created-title">
			<h2 id="created-title" class="label">Key created</h2>
			<p class="created-meta">
				<strong>{created.name}</strong>
				<span>Expires {dateLong(created.valid_until)}</span>
			</p>
			<div class="row key-row">
				<input
					id="key-value"
					class="field mono"
					readonly
					value={created.key}
					autocomplete="off"
					spellcheck="false"
					aria-label="API key"
					aria-describedby="key-note"
					onfocus={(e) => e.currentTarget.select()}
					{@attach selectAll}
				/>
				<button
					type="button"
					class="icon-btn ghost tip-end"
					data-tip={copyLabel}
					aria-label="Copy API key"
					onclick={() => copyKey(created.key)}
				>
					{@render icon(copyLabel === 'Copied' ? 'check' : 'copy')}
				</button>
				<span class="sr-only" aria-live="polite">{copyLabel === 'Copy key' ? '' : copyLabel}</span>
			</div>
			<p id="key-note" class="note">
				Shown once. Forflow keeps only a hash of this key and cannot show it again. If you lose it,
				revoke it and create a new one.
			</p>
			<div class="buttons">
				<button type="button" class="text-btn" onclick={dismiss}>Done</button>
			</div>
		</section>
	{/if}

	{#if data.apiKeys.length}
		<div class="table-wrap">
			<table>
				<thead>
					<tr>
						<th class="label" scope="col">Name</th>
						<th class="label id-col" scope="col">ID</th>
						<th class="label time created-col" scope="col">Created (UTC)</th>
						<th class="label time" scope="col">Expires (UTC)</th>
						<th scope="col"><span class="sr-only">Actions</span></th>
					</tr>
				</thead>
				<tbody>
					{#each data.apiKeys as k (k.id)}
						<tr class:armed={armed === k.id}>
							<td class="name">{k.name}</td>
							<td class="mono dim id-col" title={k.id}>{k.id.slice(0, 8)}</td>
							<td class="time created-col">
								<time datetime={k.created_at}>{dateShort(k.created_at)}</time>
							</td>
							<td class="time">
								{#if k.expired}<span class="fail">Expired</span>{/if}
								<time datetime={k.valid_until} class:dim={k.expired}
									>{dateShort(k.valid_until)}</time
								>
							</td>
							<td class="act">
								{#if armed === k.id}
									<form
										method="POST"
										action="?/revoke"
										class="confirm"
										use:enhance={() => {
											revoking = k.id;
											return async ({ update }) => {
												await update();
												revoking = null;
												armed = null;
											};
										}}
									>
										<input type="hidden" name="key_id" value={k.id} />
										<button
											class="btn btn-s btn-danger"
											disabled={revoking === k.id}
											aria-label="Revoke API key {k.name}">Revoke</button
										>
										<button
											type="button"
											class="btn btn-s btn-ghost"
											onclick={disarm}
											{@attach focus}>Cancel</button
										>
									</form>
								{:else}
									<button
										type="button"
										id="revoke-{k.id}"
										class="icon-btn tip-end"
										data-tip="Revoke key…"
										aria-label="Revoke API key {k.name}"
										onclick={() => (armed = k.id)}
									>
										{@render icon('trash')}
									</button>
								{/if}
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	{:else}
		<div class="empty">
			<div class="grille" aria-hidden="true"></div>
			<p>No API keys in {data.environment.name} yet. Create the first one above.</p>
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

	.create {
		display: grid;
		gap: 8px;
		padding: 20px 28px;
		border-bottom: 1px solid var(--rule);
	}

	.row {
		display: flex;
		align-items: flex-end;
		gap: 10px;
		max-width: 720px;
	}

	.cell {
		display: grid;
		gap: 8px;
		min-width: 0;
	}

	.cell.grow {
		flex: 1 1 auto;
	}

	.select {
		width: 168px;
		padding-right: 36px;
		appearance: none;
		background: var(--panel)
			url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 24 24' width='16' height='16' fill='none' stroke='%235e5e5a' stroke-width='1.5' stroke-linecap='round' stroke-linejoin='round'%3E%3Cpath d='m6 9 6 6 6-6'/%3E%3C/svg%3E")
			no-repeat right 12px center;
		cursor: pointer;
	}

	.select:has(option[value='']:checked) {
		color: var(--ink-3);
	}

	.strip {
		display: grid;
		gap: 8px;
		padding: 20px 28px;
		border-bottom: 1px solid var(--rule);
		background: var(--panel-sunk);
	}

	.created-meta {
		display: flex;
		flex-wrap: wrap;
		gap: 4px 12px;
		margin-bottom: 4px;
		color: var(--ink-2);
	}

	.created-meta strong {
		color: var(--ink);
		font-weight: 600;
		overflow-wrap: anywhere;
	}

	.key-row {
		align-items: center;
		max-width: 760px;
	}

	.note {
		max-width: 68ch;
		margin-top: 2px;
		color: var(--ink-2);
	}

	.buttons {
		display: flex;
		margin-top: 6px;
	}

	.text-btn {
		height: 32px;
		margin-left: -4px;
		padding: 0 4px;
		border: 0;
		background: none;
		color: var(--ink-2);
		font: 500 14px var(--sans);
		cursor: pointer;
	}

	.text-btn:hover {
		color: var(--ink);
		text-decoration: underline;
		text-underline-offset: 3px;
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

	tbody tr.armed,
	tbody tr.armed:hover {
		background: var(--ground);
	}

	.name {
		font-weight: 600;
		overflow-wrap: anywhere;
	}

	.dim {
		color: var(--ink-2);
	}

	th.time,
	.time {
		text-align: right;
		white-space: nowrap;
		font-variant-numeric: tabular-nums;
	}

	.time .fail {
		margin-right: 8px;
	}

	.act {
		box-sizing: content-box;
		width: 150px;
		min-width: 150px;
		padding-block: 9px;
		text-align: right;
		white-space: nowrap;
	}

	.confirm {
		display: inline-flex;
		gap: 8px;
	}

	.btn-s {
		height: 32px;
		padding: 0 12px;
		font-size: 14px;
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
		.create,
		.strip {
			padding: 16px;
		}

		h1 {
			font-size: 24px;
		}

		.row {
			flex-direction: column;
			align-items: stretch;
		}

		.key-row {
			flex-direction: row;
		}

		.select {
			width: 100%;
		}

		th,
		td {
			padding-inline: 16px;
		}

		.id-col,
		.created-col {
			display: none;
		}

		.time .fail {
			display: flex;
			justify-content: flex-end;
			margin: 0 0 2px;
		}

		.act {
			width: 1%;
			min-width: 0;
		}
	}
</style>

<script lang="ts">
	import { tick } from 'svelte';
	import { enhance } from '$app/forms';
	import Overview from '#lib/Overview.svelte';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();

	let openId = $state<string | null>(null);
	let confirmName = $state('');
	let deleting = $state(false);
	const createForm = $derived(form && 'deleteId' in form ? null : form);
	const confirmError = $derived(form && 'deleteId' in form ? form.message : undefined);

	async function close() {
		const id = openId;
		openId = null;
		confirmName = '';
		await tick();
		document.getElementById(`del-env-${id}`)?.focus();
	}

	const focus = (node: HTMLElement) => node.focus();
</script>

<svelte:window
	onkeydown={(e) => {
		if (e.key === 'Escape' && openId) close();
	}}
/>

{#snippet rowAction(env: { id: string; name: string })}
	<button
		type="button"
		id="del-env-{env.id}"
		class="icon-btn tip-end"
		data-tip="Delete environment…"
		aria-label="Delete environment {env.name}"
		aria-expanded={openId === env.id}
		aria-controls="delete-env-{env.id}"
		onclick={() => {
			if (openId === env.id) return close();
			openId = env.id;
			confirmName = '';
		}}
	>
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
			<path d="M4 7h16M9.5 7V4.5h5V7M6.5 7l1 12.5h9l1-12.5M10 11v5M14 11v5" />
		</svg>
	</button>
{/snippet}

{#snippet rowDetail(env: { id: string; name: string })}
	<form
		id="delete-env-{env.id}"
		method="POST"
		action="?/deleteEnvironment"
		use:enhance={() => {
			deleting = true;
			return async ({ result, update }) => {
				await update();
				deleting = false;
				if (result.type === 'success') openId = null;
			};
		}}
	>
		<h2 class="label">Delete environment</h2>
		<p class="note">
			Deletes {env.name}, its applications, and their endpoints. Pending deliveries are canceled.
			This cannot be undone.
		</p>
		<input type="hidden" name="environment_id" value={env.id} />
		<label for="confirm-env-{env.id}">Type <strong>{env.name}</strong> to confirm</label>
		<div class="row">
			<input
				id="confirm-env-{env.id}"
				class="field"
				name="confirm"
				required
				autocomplete="off"
				spellcheck="false"
				bind:value={confirmName}
				aria-invalid={confirmError ? 'true' : undefined}
				aria-describedby={confirmError ? 'confirm-env-error' : undefined}
				{@attach focus}
			/>
			<button class="btn btn-danger" disabled={confirmName.trim() !== env.name || deleting}>
				{deleting ? 'Deleting…' : 'Delete environment'}
			</button>
			<button type="button" class="btn btn-ghost" onclick={close}>Cancel</button>
		</div>
		{#if confirmError}
			<p id="confirm-env-error" class="error">{confirmError}</p>
		{/if}
	</form>
{/snippet}

<Overview
	title="Environments"
	intro="An environment keeps its own applications apart from the others, like production and staging."
	field={{ id: 'env-name', label: 'New environment', placeholder: 'production' }}
	records={data.environments}
	href={(id) => `/environments/${id}/applications`}
	empty="No environments yet. Create the first one above."
	form={createForm}
	{rowAction}
	{rowDetail}
	{openId}
/>

<style>
	form {
		display: grid;
		gap: 8px;
	}

	.note {
		max-width: 68ch;
		margin: 2px 0 6px;
		color: var(--ink-2);
	}

	.row {
		display: flex;
		gap: 10px;
		max-width: 760px;
	}

	@media (max-width: 800px) {
		.row {
			flex-direction: column;
		}
	}
</style>

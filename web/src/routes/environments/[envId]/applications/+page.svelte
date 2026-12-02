<script lang="ts">
	import Overview from '#lib/Overview.svelte';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
</script>

<Overview
	title="Applications"
	intro="An application groups the endpoints that receive your webhooks."
	field={{ id: 'app-name', label: 'New application', placeholder: 'billing-service' }}
	records={data.applications}
	href={(id) => `/environments/${data.environment.id}/applications/${id}`}
	empty="No applications in {data.environment.name} yet. Create the first one above."
	{form}
/>

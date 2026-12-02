<script lang="ts">
	import Overview from '#lib/Overview.svelte';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
</script>

<Overview
	title="Environments"
	intro="An environment keeps its own applications apart from the others, like production and staging."
	field={{ id: 'env-name', label: 'New environment', placeholder: 'production' }}
	records={data.environments}
	href={(id) => `/environments/${id}/applications`}
	empty="No environments yet. Create the first one above."
	{form}
/>

import { error } from '@sveltejs/kit';
import { api, type Application } from '#lib/server/api.ts';

export const load = async ({ fetch, params, parent }) => {
	const { environments } = await parent();
	const environment = environments.find((e) => e.id === params.envId);
	if (!environment) error(404, 'Environment not found.');

	return {
		environment,
		applications: await api<Application[]>(fetch, `/environments/${environment.id}/applications`)
	};
};

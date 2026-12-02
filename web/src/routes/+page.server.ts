import { redirect } from '@sveltejs/kit';
import { api, type Environment } from '#lib/server/api.ts';

export const load = async ({ fetch }) => {
	const [first] = await api<Environment[]>(fetch, '/environments');
	redirect(307, first ? `/environments/${first.id}/applications` : '/environments');
};

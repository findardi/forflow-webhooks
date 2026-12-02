import { fail, redirect } from '@sveltejs/kit';
import { api, ApiError, type Environment } from '#lib/server/api.ts';

export const actions = {
	create: async ({ request, fetch }) => {
		const name = String((await request.formData()).get('name') ?? '').trim();
		if (!name) return fail(400, { name, message: 'Give the environment a name.' });

		let env: Environment;
		try {
			env = await api<Environment>(fetch, '/environments', { name });
		} catch (e) {
			if (e instanceof ApiError && e.status === 400) {
				return fail(400, { name, message: 'Name is required, up to 100 characters.' });
			}
			throw e;
		}
		redirect(303, `/environments/${env.id}/applications`);
	}
};

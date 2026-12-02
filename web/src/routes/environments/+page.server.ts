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
	},
	deleteEnvironment: async ({ request, fetch }) => {
		const data = await request.formData();
		const id = String(data.get('environment_id') ?? '');
		const typed = String(data.get('confirm') ?? '').trim();
		const env = (await api<Environment[]>(fetch, '/environments')).find((e) => e.id === id);
		if (env && typed !== env.name) {
			return fail(400, {
				deleteId: id,
				confirm: typed,
				message: 'Type the exact environment name to delete it.'
			});
		}
		if (env) {
			try {
				await api(fetch, `/environments/${env.id}`, undefined, 'DELETE');
			} catch (e) {
				if (!(e instanceof ApiError && e.status === 404)) throw e;
			}
		}
		return { deleted: id };
	}
};

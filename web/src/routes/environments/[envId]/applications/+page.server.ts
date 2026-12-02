import { fail, redirect } from '@sveltejs/kit';
import { api, ApiError, type Application } from '#lib/server/api.ts';

export const actions = {
	create: async ({ request, fetch, params }) => {
		const name = String((await request.formData()).get('name') ?? '').trim();
		if (!name) return fail(400, { name, message: 'Give the application a name.' });

		const base = `/environments/${params.envId}/applications`;
		let app: Application;
		try {
			app = await api<Application>(fetch, base, { name });
		} catch (e) {
			if (e instanceof ApiError && e.status === 400) {
				return fail(400, { name, message: 'Name is required, up to 100 characters.' });
			}
			if (e instanceof ApiError && e.status === 404) {
				return fail(404, { name, message: 'This environment no longer exists.' });
			}
			throw e;
		}
		redirect(303, `${base}/${app.id}`);
	}
};

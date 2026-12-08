import { fail } from '@sveltejs/kit';
import { api, ApiError, type ApiKey, type CreatedApiKey } from '#lib/server/api.ts';

const expiries = [
	{ value: '7days', label: '7 days' },
	{ value: '30days', label: '30 days' },
	{ value: '90days', label: '90 days' },
	{ value: '120days', label: '120 days' }
];

export const load = async ({ fetch, params }) => {
	const keys = await api<ApiKey[]>(fetch, `/environments/${params.envId}/api-keys`);
	const now = Date.now();
	return {
		expiries,
		apiKeys: keys.map((k) => ({ ...k, expired: Date.parse(k.valid_until) <= now }))
	};
};

export const actions = {
	create: async ({ request, fetch, params }) => {
		const data = await request.formData();
		const name = String(data.get('name') ?? '').trim();
		const expiresIn = String(data.get('expires_in') ?? '');

		if (!name)
			return fail(400, { name, expiresIn, field: 'name', message: 'Give the key a name.' });
		if (!expiries.some((e) => e.value === expiresIn)) {
			return fail(400, {
				name,
				expiresIn,
				field: 'expires',
				message: 'Choose when the key expires.'
			});
		}

		let created: CreatedApiKey;
		try {
			created = await api<CreatedApiKey>(fetch, `/environments/${params.envId}/api-keys`, {
				name,
				expired_in: expiresIn
			});
		} catch (e) {
			if (e instanceof ApiError && e.status === 400) {
				return e.message.startsWith('invalid name')
					? fail(400, {
							name,
							expiresIn,
							field: 'name',
							message: 'Name is required, up to 100 characters.'
						})
					: fail(400, {
							name,
							expiresIn,
							field: 'expires',
							message: 'Choose when the key expires.'
						});
			}
			if (e instanceof ApiError && e.status === 404) {
				return fail(404, {
					name,
					expiresIn,
					field: 'name',
					message: 'This environment no longer exists.'
				});
			}
			throw e;
		}
		return { created };
	},
	revoke: async ({ request, fetch }) => {
		const id = String((await request.formData()).get('key_id') ?? '');
		try {
			await api(fetch, `/api-keys/${id}`, undefined, 'DELETE');
		} catch (e) {
			if (!(e instanceof ApiError && (e.status === 400 || e.status === 404))) throw e;
		}
		return { revoked: id };
	}
};

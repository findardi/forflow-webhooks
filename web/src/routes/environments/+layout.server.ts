import { api, type Environment } from '#lib/server/api.ts';

export const load = async ({ fetch }) => ({
	environments: await api<Environment[]>(fetch, '/environments')
});

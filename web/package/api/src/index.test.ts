import { describe, expect, it } from 'vitest';
import { createGooseApi } from './index.js';

describe('createGooseApi (placeholder)', () => {
	it('fails loudly until the OpenAPI spec lands', async () => {
		const api = createGooseApi({ baseUrl: 'http://localhost:8080' });
		await expect(api.getSession()).rejects.toThrow('not implemented');
		await expect(api.subscribeStoryEvents(() => {})).rejects.toThrow('not implemented');
	});
});

import { catalog } from '#lib/catalog.server.js';

export const load = () => ({ roles: catalog().roles });

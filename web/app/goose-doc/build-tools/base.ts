// The operator serves the embedded build under /doc (internal/feature/api/server.go);
// `vite dev` serves at the root. `vite preview` serves the production build, so it
// needs the same base the build was made with.
export const docBase = (command: string, isPreview?: boolean) =>
	command === 'build' || isPreview ? '/doc' : '';

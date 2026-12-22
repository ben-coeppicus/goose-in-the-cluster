import type { Attachment } from 'svelte/attachments';

/**
 * Attach to a prose container: adds a copy button to each highlighted code
 * block. The blocks are static markup from the Markdown compiler, so adding a
 * child to them does not fight Svelte's DOM.
 */
export function copyButtons(labels: { copy: string; copied: string }): Attachment<HTMLElement> {
	return (root) => {
		const cleanups: (() => void)[] = [];
		for (const pre of root.querySelectorAll<HTMLElement>('pre.twinkleplop')) {
			const button = document.createElement('button');
			button.type = 'button';
			button.className = 'copy-button';
			button.setAttribute('aria-label', labels.copy);
			button.title = labels.copy;
			button.innerHTML =
				'<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect width="14" height="14" x="8" y="8" rx="2"/><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/></svg>';
			let timer: ReturnType<typeof setTimeout>;
			const onClick = async () => {
				await navigator.clipboard.writeText(pre.querySelector('code')?.textContent ?? '');
				button.dataset.copied = '';
				button.title = labels.copied;
				button.setAttribute('aria-label', labels.copied);
				clearTimeout(timer);
				timer = setTimeout(() => {
					delete button.dataset.copied;
					button.title = labels.copy;
					button.setAttribute('aria-label', labels.copy);
				}, 1500);
			};
			button.addEventListener('click', onClick);
			pre.append(button);
			cleanups.push(() => {
				clearTimeout(timer);
				button.removeEventListener('click', onClick);
				button.remove();
			});
		}
		return () => cleanups.forEach((c) => c());
	};
}

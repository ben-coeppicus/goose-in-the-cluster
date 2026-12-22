export interface IdleHider {
	/** Input happened: show, and restart the countdown. */
	poke(): void;
	/** While held (e.g. keyboard focus inside) it never hides. */
	hold(held: boolean): void;
	destroy(): void;
}

/** Reports `true`/`false` visibility changes; hides after `delay` ms without input. */
export function createIdleHider(options: {
	delay: number;
	onChange: (visible: boolean) => void;
}): IdleHider {
	let visible = true;
	let held = false;
	let timer: ReturnType<typeof setTimeout> | undefined;

	const set = (next: boolean) => {
		if (next === visible) return;
		visible = next;
		options.onChange(next);
	};
	const arm = () => {
		clearTimeout(timer);
		if (held) return;
		timer = setTimeout(() => set(false), options.delay);
	};

	arm();
	return {
		poke() {
			set(true);
			arm();
		},
		hold(next) {
			held = next;
			if (held) set(true);
			arm();
		},
		destroy() {
			clearTimeout(timer);
		}
	};
}

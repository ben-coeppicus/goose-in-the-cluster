import { m } from '#lib/paraglide/messages.js';
import { gameLabels } from '../game.svelte.js';

/** Translated names for API enum values; unknown values fall back to the raw value. */
export function text() {
	const game = gameLabels();
	const tables = {
		phase: game.phases,
		beatKind: game.beatKinds,
		task: {
			pending: m.task_pending(),
			active: m.task_active(),
			verified: m.task_verified(),
			partial: m.task_partial(),
			missed: m.task_missed()
		},
		director: { adaptive: m.director_adaptive(), manual: m.director_manual() },
		dimension: {
			speed: m.dim_speed(),
			correctness: m.dim_correctness(),
			cost: m.dim_cost(),
			style: m.dim_style(),
			learning: m.dim_learning(),
			teamwork: m.dim_teamwork()
		},
		vital: {
			healthy: m.vital_healthy(),
			degraded: m.vital_degraded(),
			critical: m.vital_critical(),
			unknown: m.vital_unknown()
		}
	} as Record<string, Record<string, string>>;
	return {
		paused: game.paused,
		of: (table: keyof typeof tables, key: string) => tables[table][key] ?? key
	};
}

export type Text = ReturnType<typeof text>;

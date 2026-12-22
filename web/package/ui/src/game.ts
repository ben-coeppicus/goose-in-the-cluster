/** Phases along the journey track, in order. `reset` shares the last stop. */
export const JOURNEY = [
	'lobby',
	'staging',
	'brief',
	'adventure',
	'reckoning',
	'debrief',
	'ended'
] as const;

export function journeyIndex(phase: string): number {
	if (phase === 'reset') return JOURNEY.length - 1;
	const index = (JOURNEY as readonly string[]).indexOf(phase);
	return index < 0 ? 0 : index;
}

/** Position of a journey stop along the track, 0..100. */
export function journeyPercent(index: number): number {
	return (index / (JOURNEY.length - 1)) * 100;
}

export type ChaosLevel = 'calm' | 'rising' | 'intense';

export function chaosLevel(tier: number): ChaosLevel {
	return tier >= 4 ? 'intense' : tier === 3 ? 'rising' : 'calm';
}

export function clampPercent(value: number | undefined): number {
	return Math.min(100, Math.max(0, Math.round(value ?? 0)));
}

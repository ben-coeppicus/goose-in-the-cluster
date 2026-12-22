// Enum -> translated label for catalog values. Unknown values fall back to the raw id,
// so a new frame or domain in content/ never breaks a page.
import { m } from '#lib/paraglide/messages.js';

type Fn = () => string;
const table = (entries: Record<string, Fn>) => (id: string) => entries[id]?.() ?? id;

export const lengthLabel = table({
	short: m.length_short,
	medium: m.length_medium,
	long: m.length_long,
	capstone: m.length_capstone
});
export const difficultyLabel = table({
	gentle: m.difficulty_gentle,
	standard: m.difficulty_standard,
	spicy: m.difficulty_spicy
});
export const frameLabel = table({
	coop: m.frame_coop,
	saboteur: m.frame_saboteur,
	parallel: m.frame_parallel,
	race: m.frame_race,
	mastery: m.frame_mastery
});
export const clusterLabel = table({ byo: m.cluster_byo, provisioned: m.cluster_provisioned });
export const domainLabel = table({
	workloads: m.domain_workloads,
	networking: m.domain_networking,
	security: m.domain_security,
	observability: m.domain_observability,
	storage: m.domain_storage,
	'ci-cd': m['domain_ci-cd'],
	architecture: m.domain_architecture
});
export const knobLabel = table({
	conceptTier: m.knob_conceptTier,
	chaosIntensity: m.knob_chaosIntensity,
	timePressure: m.knob_timePressure,
	informationScarcity: m.knob_informationScarcity,
	coordinationComplexity: m.knob_coordinationComplexity
});
export const scoreLabel = table({
	speed: m.score_speed,
	correctness: m.score_correctness,
	cost: m.score_cost,
	style: m.score_style,
	learning: m.score_learning,
	teamwork: m.score_teamwork
});
export const abilityLabel = table({
	favor: m.ability_favor,
	intervention: m.ability_intervention,
	report: m.ability_report,
	shortcut: m.ability_shortcut
});

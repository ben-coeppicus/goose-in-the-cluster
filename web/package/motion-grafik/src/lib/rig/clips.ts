import type { Clip } from './types.js';

/**
 * Mood clips as keyframe data. These compile to CSS @keyframes (see css.ts) so
 * idle loops cost zero JS per frame — what makes 30+ geese cheap. Transforms
 * are CSS strings applied around each part's pivot; opacity crossfades the
 * folded/extended wing. GSAP handles mood transitions and scripted sequences.
 */
export const CLIPS: Clip[] = [
	{
		mood: 'idle',
		duration: 4,
		tracks: [
			{
				part: 'body',
				frames: [
					{ t: 0, transform: 'scaleY(1)' },
					{ t: 0.5, transform: 'scaleY(1.02)' },
					{ t: 1, transform: 'scaleY(1)' }
				]
			},
			{
				part: 'neck',
				frames: [
					{ t: 0, transform: 'rotate(0deg)' },
					{ t: 0.35, transform: 'rotate(1.5deg)' },
					{ t: 0.7, transform: 'rotate(-1deg)' },
					{ t: 1, transform: 'rotate(0deg)' }
				]
			},
			{
				part: 'head',
				frames: [
					{ t: 0, transform: 'rotate(0deg)' },
					{ t: 0.5, transform: 'rotate(-1.5deg)' },
					{ t: 1, transform: 'rotate(0deg)' }
				]
			},
			{
				part: 'tail',
				frames: [
					{ t: 0, transform: 'rotate(0deg)' },
					{ t: 0.5, transform: 'rotate(3deg)' },
					{ t: 1, transform: 'rotate(0deg)' }
				]
			},
			{
				part: 'eye',
				frames: [
					{ t: 0, transform: 'scaleY(1)' },
					{ t: 0.88, transform: 'scaleY(1)' },
					{ t: 0.92, transform: 'scaleY(0.1)' },
					{ t: 0.96, transform: 'scaleY(1)' },
					{ t: 1, transform: 'scaleY(1)' }
				]
			}
		]
	},
	{
		mood: 'waddle',
		duration: 0.7,
		tracks: [
			{
				part: 'rock',
				frames: [
					{ t: 0, transform: 'rotate(-4deg)' },
					{ t: 0.5, transform: 'rotate(4deg)' },
					{ t: 1, transform: 'rotate(-4deg)' }
				]
			},
			{
				part: 'legBack',
				frames: [
					{ t: 0, transform: 'rotate(7deg)' },
					{ t: 0.5, transform: 'rotate(-7deg)' },
					{ t: 1, transform: 'rotate(7deg)' }
				]
			},
			{
				part: 'legFront',
				frames: [
					{ t: 0, transform: 'rotate(-7deg)' },
					{ t: 0.5, transform: 'rotate(7deg)' },
					{ t: 1, transform: 'rotate(-7deg)' }
				]
			},
			{
				part: 'neck',
				frames: [
					{ t: 0, transform: 'rotate(2deg)' },
					{ t: 0.5, transform: 'rotate(-2deg)' },
					{ t: 1, transform: 'rotate(2deg)' }
				]
			},
			{
				part: 'head',
				frames: [
					{ t: 0, transform: 'rotate(-2deg)' },
					{ t: 0.5, transform: 'rotate(2deg)' },
					{ t: 1, transform: 'rotate(-2deg)' }
				]
			},
			{
				part: 'tail',
				frames: [
					{ t: 0, transform: 'rotate(-3deg)' },
					{ t: 0.5, transform: 'rotate(3deg)' },
					{ t: 1, transform: 'rotate(-3deg)' }
				]
			}
		]
	},
	{
		mood: 'honk',
		duration: 0.9,
		tracks: [
			{
				part: 'neck',
				frames: [
					{ t: 0, transform: 'rotate(0deg)' },
					{ t: 0.4, transform: 'rotate(-9deg)' },
					{ t: 1, transform: 'rotate(0deg)' }
				]
			},
			{
				part: 'head',
				frames: [
					{ t: 0, transform: 'rotate(0deg)' },
					{ t: 0.4, transform: 'rotate(-13deg)' },
					{ t: 1, transform: 'rotate(0deg)' }
				]
			},
			{
				part: 'beakUpper',
				frames: [
					{ t: 0, transform: 'rotate(0deg)' },
					{ t: 0.4, transform: 'rotate(-8deg)' },
					{ t: 1, transform: 'rotate(0deg)' }
				]
			},
			{
				part: 'beakLower',
				frames: [
					{ t: 0, transform: 'rotate(0deg)' },
					{ t: 0.4, transform: 'rotate(18deg)' },
					{ t: 1, transform: 'rotate(0deg)' }
				]
			},
			{
				part: 'body',
				frames: [
					{ t: 0, transform: 'rotate(0deg)' },
					{ t: 0.4, transform: 'rotate(2deg)' },
					{ t: 1, transform: 'rotate(0deg)' }
				]
			},
			{
				part: 'eye',
				frames: [
					{ t: 0, transform: 'scaleY(1)' },
					{ t: 0.4, transform: 'scaleY(0.6)' },
					{ t: 1, transform: 'scaleY(1)' }
				]
			}
		]
	},
	{
		mood: 'flap',
		duration: 0.4,
		tracks: [
			{
				part: 'wing',
				frames: [
					{ t: 0, opacity: 0 },
					{ t: 1, opacity: 0 }
				]
			},
			{
				part: 'wingUp',
				frames: [
					{ t: 0, transform: 'rotate(-32deg)', opacity: 1 },
					{ t: 0.5, transform: 'rotate(22deg)', opacity: 1 },
					{ t: 1, transform: 'rotate(-32deg)', opacity: 1 }
				]
			},
			{
				part: 'rock',
				frames: [
					{ t: 0, transform: 'translateY(0px)' },
					{ t: 0.5, transform: 'translateY(-7px)' },
					{ t: 1, transform: 'translateY(0px)' }
				]
			},
			{
				part: 'legBack',
				frames: [
					{ t: 0, transform: 'rotate(12deg)' },
					{ t: 1, transform: 'rotate(12deg)' }
				]
			},
			{
				part: 'legFront',
				frames: [
					{ t: 0, transform: 'rotate(12deg)' },
					{ t: 1, transform: 'rotate(12deg)' }
				]
			}
		]
	},
	{
		mood: 'panic',
		duration: 0.3,
		tracks: [
			{
				part: 'wing',
				frames: [
					{ t: 0, opacity: 0 },
					{ t: 1, opacity: 0 }
				]
			},
			{
				part: 'wingUp',
				frames: [
					{ t: 0, transform: 'rotate(-22deg)', opacity: 1 },
					{ t: 0.5, transform: 'rotate(16deg)', opacity: 1 },
					{ t: 1, transform: 'rotate(-22deg)', opacity: 1 }
				]
			},
			{
				part: 'head',
				frames: [
					{ t: 0, transform: 'rotate(-10deg)' },
					{ t: 0.5, transform: 'rotate(10deg)' },
					{ t: 1, transform: 'rotate(-10deg)' }
				]
			},
			{
				part: 'neck',
				frames: [
					{ t: 0, transform: 'rotate(-4deg)' },
					{ t: 0.5, transform: 'rotate(4deg)' },
					{ t: 1, transform: 'rotate(-4deg)' }
				]
			},
			{
				part: 'rock',
				frames: [
					{ t: 0, transform: 'translateX(-1.5px)' },
					{ t: 0.5, transform: 'translateX(1.5px)' },
					{ t: 1, transform: 'translateX(-1.5px)' }
				]
			},
			{
				part: 'eye',
				frames: [
					{ t: 0, transform: 'scale(1.25)' },
					{ t: 1, transform: 'scale(1.25)' }
				]
			},
			{
				part: 'beakLower',
				frames: [
					{ t: 0, transform: 'rotate(10deg)' },
					{ t: 0.5, transform: 'rotate(16deg)' },
					{ t: 1, transform: 'rotate(10deg)' }
				]
			}
		]
	}
];

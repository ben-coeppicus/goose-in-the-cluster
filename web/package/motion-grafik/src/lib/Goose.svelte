<script lang="ts">
	import { T, useTask } from '@threlte/core';

	/**
	 * Placeholder low-poly goose built from primitives, with a gentle waddle.
	 * Must be rendered inside a <Canvas> (e.g. via GooseScene).
	 * TODO: replace with the real glTF/GLB models + animation clips
	 * (idle, waddle, honk, flap, panic) via @threlte/extras useGltf.
	 */
	let {
		position = [0, 0, 0],
		color = '#f8fafc',
		waddle = true
	}: {
		position?: [number, number, number];
		color?: string;
		waddle?: boolean;
	} = $props();

	let t = $state(0);
	useTask((delta) => {
		if (waddle) t += delta;
	});
	const rock = $derived(Math.sin(t * 6) * 0.07);
</script>

<T.Group {position} rotation={[0, 0, rock]}>
	<!-- body -->
	<T.Mesh position={[0, 0.55, 0]} scale={[1, 0.8, 1.3]}>
		<T.SphereGeometry args={[0.5, 16, 12]} />
		<T.MeshStandardMaterial {color} />
	</T.Mesh>
	<!-- neck -->
	<T.Mesh position={[0, 1.05, 0.45]} rotation={[0.35, 0, 0]}>
		<T.CylinderGeometry args={[0.12, 0.16, 0.8, 10]} />
		<T.MeshStandardMaterial {color} />
	</T.Mesh>
	<!-- head -->
	<T.Mesh position={[0, 1.45, 0.6]}>
		<T.SphereGeometry args={[0.2, 14, 10]} />
		<T.MeshStandardMaterial {color} />
	</T.Mesh>
	<!-- beak -->
	<T.Mesh position={[0, 1.42, 0.82]} rotation={[Math.PI / 2, 0, 0]}>
		<T.ConeGeometry args={[0.08, 0.25, 8]} />
		<T.MeshStandardMaterial color="#f59e0b" />
	</T.Mesh>
	<!-- eyes -->
	<T.Mesh position={[0.1, 1.52, 0.72]}>
		<T.SphereGeometry args={[0.035, 8, 6]} />
		<T.MeshStandardMaterial color="#0f172a" />
	</T.Mesh>
	<T.Mesh position={[-0.1, 1.52, 0.72]}>
		<T.SphereGeometry args={[0.035, 8, 6]} />
		<T.MeshStandardMaterial color="#0f172a" />
	</T.Mesh>
	<!-- tail -->
	<T.Mesh position={[0, 0.7, -0.6]} rotation={[-0.8, 0, 0]}>
		<T.ConeGeometry args={[0.15, 0.4, 8]} />
		<T.MeshStandardMaterial {color} />
	</T.Mesh>
</T.Group>

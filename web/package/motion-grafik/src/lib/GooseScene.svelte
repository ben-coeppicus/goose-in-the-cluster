<script lang="ts">
	import { Canvas, T } from '@threlte/core';
	import type { Snippet } from 'svelte';
	import CameraAim from './CameraAim.svelte';

	/**
	 * Shared 3D stage: camera, lights, ground. Render Goose components
	 * (or future flock/glTF content) as children.
	 */
	let {
		children,
		cameraPosition = [5, 3.5, 7],
		lookAt = [0, 0.8, 0]
	}: {
		children: Snippet;
		cameraPosition?: [number, number, number];
		lookAt?: [number, number, number];
	} = $props();
</script>

<div class="h-full w-full">
	<Canvas>
		<T.PerspectiveCamera makeDefault position={cameraPosition} fov={45} />
		<CameraAim target={lookAt} />
		<T.AmbientLight intensity={0.7} />
		<T.DirectionalLight position={[5, 8, 5]} intensity={1.4} />
		<T.Mesh rotation={[-Math.PI / 2, 0, 0]} position={[0, -0.01, 0]}>
			<T.PlaneGeometry args={[40, 40]} />
			<T.MeshStandardMaterial color="#86efac" />
		</T.Mesh>
		{@render children()}
	</Canvas>
</div>

<script lang="ts">
	import { useThrelte } from '@threlte/core';

	/** Points the default camera at a target. Render inside a <Canvas>. */
	let { target = [0, 0.8, 0] }: { target?: [number, number, number] } = $props();

	const { camera } = useThrelte();

	$effect(() => {
		const cam = camera.current;
		const [x, y, z] = target;
		cam.lookAt(x, y, z);
	});
</script>

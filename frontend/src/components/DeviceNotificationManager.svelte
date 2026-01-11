<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { browser } from '$app/environment';
	import { EventsOn, EventsOff } from '../../wailsjs/runtime/runtime';
	import DeviceNotificationToast from './DeviceNotificationToast.svelte';

	let devices: any[] = [];

	onMount(() => {
		if (browser) {
			EventsOn('storage:device-inserted', handleDeviceInserted);
			EventsOn('storage:device-removed', handleDeviceRemoved);
		}
	});

	onDestroy(() => {
		if (browser) {
			EventsOff('storage:device-inserted');
			EventsOff('storage:device-removed');
		}
	});

	function handleDeviceInserted(device: any) {
		// Only show if has images
		if (device.has_images && device.image_count > 0) {
			devices = [...devices, device];
		}
	}

	function handleDeviceRemoved(device: any) {
		devices = devices.filter(d => d.id !== device.id);
	}

	function handleDismiss(deviceId: string) {
		devices = devices.filter(d => d.id !== deviceId);
	}
</script>

<div class="notification-container">
	{#each devices as device (device.id)}
		<DeviceNotificationToast
			{device}
			on:dismiss={() => handleDismiss(device.id)}
		/>
	{/each}
</div>

<style>
	.notification-container {
		position: fixed;
		top: 20px;
		right: 20px;
		z-index: 1000;
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
</style>

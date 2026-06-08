<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { auth } from '$lib/stores/auth.svelte';

	onMount(() => {
		auth.logout();
		goto('/login');
	});
</script>

<div class="flex h-screen items-center justify-center bg-[#1e1c2a]">
	<div class="flex flex-col items-center gap-4">
		<div class="h-10 w-10 animate-spin rounded-full border-4 border-[#8b79f7] border-t-transparent"></div>
		<p class="text-gray-400">Logging out...</p>
	</div>
</div>

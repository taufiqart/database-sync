<script lang="ts">
	import { Toaster } from '$lib/components/ui/sonner';
	import './layout.css';
	import favicon from '$lib/assets/favicon.svg';

	let { children } = $props();
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

<Toaster position="top-right" />

<!-- Guest/public layout (login, 404, landing) -->
<main class="min-h-screen bg-[#1e1c2a] text-white">
	{@render children()}
</main>

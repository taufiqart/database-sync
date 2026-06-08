<script lang="ts">
	import { auth } from '$lib/stores/auth.svelte';
	import { page } from '$app/stores';
	import { goto } from '$app/navigation';
	import {
		LayoutDashboard,
		Database,
		Workflow,
		Activity,
		Users,
		LogOut,
		Search,
		Bell,
		Zap,
		ChevronRight
	} from '@lucide/svelte';

	let { children } = $props();

	// Centralized auth check — redirect to login if not authenticated
	if (!auth.isAuthenticated) {
		goto('/login');
	}

	let isExpanded = $state(false);

	const navItems = [
		{ href: '/dashboard', label: 'Dashboard', icon: LayoutDashboard },
		{ href: '/connections', label: 'Connections', icon: Database },
		{ href: '/jobs', label: 'Sync Jobs', icon: Workflow },
		{ href: '/executions', label: 'Executions', icon: Activity },
		{ href: '/users', label: 'Users', icon: Users, role: 'admin' },
		{ href: '/settings', label: 'Settings', icon: Zap, role: 'admin' },
		{ href: '/logout', label: 'Log Out', icon: LogOut }
	] as const;

	function isActive(href: string): boolean {
		return $page.url.pathname.startsWith(href);
	}
</script>

<!-- Main App Container (authenticated) -->
<div class="relative flex overflow-hidden bg-[#1e1c2a] text-white">
	<!-- Sidebar -->
	<aside
		class="relative z-20 flex h-screen flex-col py-8 transition-[width] duration-300 ease-in-out {isExpanded
			? 'w-64'
			: 'w-24'}"
	>
		<!-- Logo -->
		<div
			class="mb-12 flex h-12 w-full items-center transition-all duration-300 {isExpanded
				? 'px-6'
				: 'px-[24px]'}"
		>
			<div
				class="flex h-12 w-12 shrink-0 items-center justify-center rounded-full bg-blue-500 shadow-lg shadow-blue-500/30"
			>
				<Zap class="size-6 fill-white text-white" />
			</div>
			<span
				class="overflow-hidden text-xl font-bold whitespace-nowrap transition-all duration-300 {isExpanded
					? 'ml-4 max-w-[200px] opacity-100'
					: 'ml-0 max-w-0 opacity-0'}"
			>
				SyncDB
			</span>
		</div>

		<!-- Nav Icons -->
		<nav class="flex w-full flex-1 flex-col gap-6">
			{#each navItems as item}
				{#if !('role' in item) || (item as any).role === auth.user?.role}
					<div class="relative flex w-full">
						{#if isActive(item.href)}
							<!-- Active state curve background hack -->
							<div
								class="absolute inset-y-0 right-0 rounded-l-3xl bg-[#2a273b] transition-all duration-300 {isExpanded
									? 'left-4'
									: 'left-[32px]'}"
							></div>
							<div
								class="absolute -top-4 right-0 h-4 w-4 rounded-br-2xl shadow-[5px_5px_0_5px_#2a273b]"
							></div>
							<div
								class="absolute right-0 -bottom-4 h-4 w-4 rounded-tr-2xl shadow-[5px_-5px_0_5px_#2a273b]"
							></div>
						{/if}
						<a
							href={item.href}
							class="relative z-10 flex h-12 items-center justify-start overflow-hidden rounded-full transition-all duration-300 {isActive(
								item.href
							)
								? 'bg-[#8b79f7] text-white shadow-lg shadow-[#8b79f7]/40'
								: 'text-gray-500 hover:text-white'} {isExpanded
								? 'mx-6 w-[calc(100%-48px)] px-4'
								: 'mx-[24px] w-12 px-[14px]'}"
						>
							<item.icon class="size-5 shrink-0" />
							<span
								class="overflow-hidden font-medium whitespace-nowrap transition-all duration-300 {isExpanded
									? 'ml-4 max-w-[200px] opacity-100'
									: 'ml-0 max-w-0 opacity-0'}"
							>
								{item.label}
							</span>
						</a>
					</div>
				{/if}
			{/each}
		</nav>

		<!-- Bottom Button -->
		<div class="mt-auto flex w-full">
			<button
				onclick={() => (isExpanded = !isExpanded)}
				class="flex h-12 w-12 items-center justify-center rounded-full bg-rose-500 text-white shadow-lg shadow-rose-500/30 transition-all duration-300 hover:scale-105 {isExpanded
					? 'mr-6 ml-auto'
					: 'mx-auto'}"
			>
				<ChevronRight
					class="size-6 transition-transform duration-300 {isExpanded ? 'rotate-180' : ''}"
				/>
			</button>
		</div>
	</aside>

	<!-- Content Area wrapper with different bg color for active state continuity -->
	<div class="flex flex-1 flex-col rounded-l-[2.5rem] bg-[#2a273b] transition-all duration-300">
		<!-- Header -->
		<!-- <header class="flex h-24 items-center justify-between px-10">
			<h1 class="text-2xl font-bold text-white">Dashboard</h1>

			<div class="flex items-center gap-6">
				<div class="flex items-center gap-4">
					<div class="h-10 w-10 overflow-hidden rounded-full ring-2 ring-white/10">
						<img
							src="https://i.pravatar.cc/150?u=a042581f4e29026704d"
							alt="User"
							class="h-full w-full object-cover"
						/>
					</div>
				</div>
			</div>
		</header> -->

		<!-- Page Content -->
		<main class="custom-scrollbar max-h-[calc(100vh-6rem)] flex-1 overflow-auto px-10 pb-10">
			{@render children()}
		</main>
	</div>
</div>

<style>
	/* Add custom scrollbar styling */
	:global(.custom-scrollbar::-webkit-scrollbar) {
		width: 6px;
	}
	:global(.custom-scrollbar::-webkit-scrollbar-track) {
		background: transparent;
	}
	:global(.custom-scrollbar::-webkit-scrollbar-thumb) {
		background-color: rgba(255, 255, 255, 0.1);
		border-radius: 10px;
	}
</style>

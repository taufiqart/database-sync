<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { apiGet } from '$lib/api';
	import type { Execution } from '$lib/types';
	import { Activity, Loader2, Workflow, Clock } from '@lucide/svelte';

	let executions = $state<Execution[]>([]);
	let loading = $state(true);
	let error = $state<string | null>(null);

	onMount(async () => {
		try {
			// Limit to 50 for the global recent executions list
			const res = await apiGet<Execution[]>('/executions?limit=50');
			executions = res || [];
		} catch (e) {
			error = e instanceof Error ? e.message : 'Failed to load executions';
		} finally {
			loading = false;
		}
	});

	function formatDuration(startedAt: string, finishedAt: string | null): string {
		if (!finishedAt) return 'Running...';
		const start = new Date(startedAt).getTime();
		const end = new Date(finishedAt).getTime();
		const ms = end - start;
		if (ms < 1000) return `${ms}ms`;
		if (ms < 60000) return `${Math.floor(ms / 1000)}s`;
		const mins = Math.floor(ms / 60000);
		const secs = Math.floor((ms % 60000) / 1000);
		return `${mins}m ${secs}s`;
	}

	function statusColor(status: string): string {
		switch (status) {
			case 'success':
				return 'bg-[#00e6a8] text-[#00e6a8]';
			case 'running':
				return 'bg-blue-500 text-blue-500';
			case 'failed':
				return 'bg-rose-500 text-rose-500';
			default:
				return 'bg-gray-400 text-gray-400';
		}
	}
</script>

<div class="mx-auto space-y-8 p-4 pt-4 sm:p-6 lg:p-8">
	<!-- Page Header -->
	<div class="flex items-center justify-between">
		<div>
			<h1 class="text-2xl font-bold tracking-tight text-white">Global Executions</h1>
			<p class="mt-1 text-sm text-gray-400">Recent synchronization logs across all jobs</p>
		</div>
	</div>

	<!-- Loading -->
	{#if loading}
		<div class="flex min-h-[40vh] items-center justify-center">
			<Loader2 class="size-10 animate-spin text-[#8b79f7]" />
		</div>
		<!-- Error -->
	{:else if error}
		<div class="flex min-h-[40vh] items-center justify-center">
			<div class="rounded-[2rem] bg-[#1e1c2a] p-8 text-center shadow-xl">
				<p class="mb-2 text-lg font-bold text-white">Failed to load executions</p>
				<p class="mb-6 text-sm text-gray-400">{error}</p>
				<button
					class="rounded-full bg-white/10 px-6 py-2 text-sm font-medium text-white transition-colors hover:bg-white/20"
					onclick={() => window.location.reload()}>Retry</button
				>
			</div>
		</div>
		<!-- Empty -->
	{:else if executions.length === 0}
		<div class="flex min-h-[40vh] items-center justify-center">
			<div class="rounded-[2rem] border border-dashed border-white/20 p-12 text-center">
				<div class="mx-auto mb-4 flex h-20 w-20 items-center justify-center rounded-3xl bg-white/5">
					<Activity class="size-10 text-[#8b79f7]" />
				</div>
				<h3 class="mb-2 text-xl font-bold text-white">No executions yet</h3>
				<p class="mb-6 max-w-xs text-sm text-gray-400">
					Executions will appear here automatically when your jobs run.
				</p>
			</div>
		</div>
		<!-- List -->
	{:else}
		<div class="flex flex-col rounded-[2rem] bg-[#1e1c2a] p-6 shadow-xl">
			<div class="overflow-x-auto">
				<table class="w-full text-left text-sm text-gray-400">
					<thead class="border-b border-white/5 text-xs text-gray-500 uppercase">
						<tr>
							<th class="px-4 py-3 font-medium">Status</th>
							<th class="px-4 py-3 font-medium">Job Name</th>
							<th class="px-4 py-3 font-medium">Started At</th>
							<th class="px-4 py-3 font-medium">Duration</th>
							<th class="px-4 py-3 font-medium">Rows</th>
						</tr>
					</thead>
					<tbody class="divide-y divide-white/5">
						{#each executions as exec}
							<tr
								class="cursor-pointer transition-colors hover:bg-white/5"
								onclick={() => goto(`/jobs/${exec.job_id}`)}
							>
								<td class="px-4 py-4">
									<div class="flex items-center gap-2">
										<div
											class="{statusColor(
												exec.status
											)} h-2 w-2 rounded-full shadow-[0_0_8px_currentColor]"
										></div>
										<span class="text-xs font-medium tracking-wider text-gray-300 uppercase"
											>{exec.status}</span
										>
									</div>
								</td>
								<td class="px-4 py-4">
									<div class="flex items-center gap-2 text-white">
										<Workflow class="size-4 text-[#8b79f7]" />
										<span class="font-medium">{exec.job_name}</span>
									</div>
								</td>
								<td class="px-4 py-4 whitespace-nowrap">
									{new Date(exec.started_at).toLocaleString()}
								</td>
								<td class="px-4 py-4">
									<div class="flex items-center gap-1.5">
										<Clock class="size-3.5 opacity-50" />
										{formatDuration(exec.started_at, exec.finished_at)}
									</div>
								</td>
								<td class="px-4 py-4 text-white">
									{exec.rows_processed ?? '-'}
								</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		</div>
	{/if}
</div>

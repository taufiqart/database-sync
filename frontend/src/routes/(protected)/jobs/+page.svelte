<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { apiGet, apiDelete } from '$lib/api';
	import type { Job } from '$lib/types';
	import { Plus, Workflow, Loader2, Database, Clock, Pencil, Trash2, Server } from '@lucide/svelte';
	import {
		Dialog,
		DialogContent,
		DialogDescription,
		DialogFooter,
		DialogHeader,
		DialogTitle
	} from '$lib/components/ui/dialog';
	import { Button } from '$lib/components/ui/button';

	let jobs = $state<Job[]>([]);
	let loading = $state(true);
	let error = $state<string | null>(null);

	let showDeleteDialog = $state(false);
	let deletingJob = $state<Job | null>(null);
	let deleting = $state(false);

	onMount(async () => {
		try {
			const res = await apiGet<any>('/jobs');
			jobs = res?.data || [];
		} catch (e) {
			error = e instanceof Error ? e.message : 'Failed to load jobs';
		} finally {
			loading = false;
		}
	});

	function openDeleteDialog(job: Job) {
		deletingJob = job;
		showDeleteDialog = true;
	}

	async function handleDelete() {
		if (!deletingJob) return;
		deleting = true;
		try {
			await apiDelete(`/jobs/${deletingJob.id}?confirm=true`);
			jobs = jobs.filter((j) => j.id !== deletingJob!.id);
			showDeleteDialog = false;
			deletingJob = null;
		} catch (e) {
			console.error('Failed to delete job', e);
		} finally {
			deleting = false;
		}
	}

	function statusColor(status: string): string {
		switch (status) {
			case 'active':
				return 'bg-[#00e6a8] text-[#00e6a8]';
			case 'disabled':
				return 'bg-gray-400 text-gray-400';
			case 'failed':
				return 'bg-rose-500 text-rose-500';
			default:
				return 'bg-[#8b79f7] text-[#8b79f7]';
		}
	}
</script>

<div class="mx-auto space-y-8 p-4 pt-4 sm:p-6 lg:p-8">
	<!-- Page Header -->
	<div class="flex items-center justify-between">
		<div>
			<h1 class="text-2xl font-bold tracking-tight text-white">Sync Jobs</h1>
			<p class="mt-1 text-sm text-gray-400">Manage your data synchronization pipelines</p>
		</div>
		<button
			class="flex items-center gap-2 rounded-full bg-[#8b79f7] px-6 py-2.5 text-sm font-bold text-white shadow-[0_5px_15px_-3px_rgba(139,121,247,0.4)] transition-transform hover:scale-105"
			onclick={() => goto('/jobs/new')}
		>
			<Plus class="size-4" />
			Create Job
		</button>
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
				<p class="mb-2 text-lg font-bold text-white">Failed to load jobs</p>
				<p class="mb-6 text-sm text-gray-400">{error}</p>
				<button
					class="rounded-full bg-white/10 px-6 py-2 text-sm font-medium text-white transition-colors hover:bg-white/20"
					onclick={() => window.location.reload()}>Retry</button
				>
			</div>
		</div>
		<!-- Empty -->
	{:else if jobs.length === 0}
		<div class="flex min-h-[40vh] items-center justify-center">
			<div class="rounded-[2rem] border border-dashed border-white/20 p-12 text-center">
				<div class="mx-auto mb-4 flex h-20 w-20 items-center justify-center rounded-3xl bg-white/5">
					<Workflow class="size-10 text-[#8b79f7]" />
				</div>
				<h3 class="mb-2 text-xl font-bold text-white">No jobs yet</h3>
				<p class="mb-6 max-w-xs text-sm text-gray-400">
					Create your first sync job to start synchronizing data between your connections.
				</p>
				<button
					class="mx-auto flex items-center gap-2 rounded-full bg-[#8b79f7] px-6 py-2.5 text-sm font-bold text-white shadow-[0_5px_15px_-3px_rgba(139,121,247,0.4)] transition-transform hover:scale-105"
					onclick={() => goto('/jobs/new')}
				>
					<Plus class="size-4" />
					Create Job
				</button>
			</div>
		</div>
		<!-- Grid -->
	{:else}
		<div class="grid gap-6 sm:grid-cols-2 xl:grid-cols-3">
			{#each jobs as job}
				<div
					class="group relative flex flex-col rounded-[2rem] bg-[#1e1c2a] p-6 shadow-xl transition-all hover:-translate-y-2 hover:shadow-[0_15px_30px_-5px_rgba(0,0,0,0.3)]"
				>
					<div class="flex items-start justify-between">
						<div
							class="flex cursor-pointer items-center gap-4"
							role="button"
							tabindex="0"
							onclick={() => goto(`/jobs/${job.id}`)}
							onkeydown={(e) => e.key === 'Enter' && goto(`/jobs/${job.id}`)}
						>
							<div
								class="flex h-12 w-12 items-center justify-center rounded-2xl bg-[#8b79f7]/10 text-[#8b79f7] transition-colors group-hover:bg-[#8b79f7] group-hover:text-white"
							>
								<Workflow class="size-6" />
							</div>
							<div>
								<h3
									class="text-base font-bold text-white transition-colors group-hover:text-[#8b79f7]"
								>
									{job.name}
								</h3>
								<p class="text-xs text-gray-400 capitalize">{job.schedule_type || 'Manual'}</p>
							</div>
						</div>
						<div class="flex items-center gap-2">
							<div
								class="{statusColor(job.status)} h-2 w-2 rounded-full shadow-[0_0_8px_currentColor]"
							></div>
							<span class="text-[10px] tracking-wider text-gray-300 uppercase">{job.status}</span>
						</div>
					</div>

					<div
						class="mt-6 flex cursor-pointer flex-col gap-3 text-xs text-gray-400"
						role="button"
						tabindex="0"
						onclick={() => goto(`/jobs/${job.id}`)}
						onkeydown={(e) => e.key === 'Enter' && goto(`/jobs/${job.id}`)}
					>
						<div class="flex items-center gap-3">
							<Database class="size-4 shrink-0 text-white/30" />
							<span>
								{job.source_connection?.name || 'Unknown'} 
								{#if job.source_connection?.type}
									<span class="ml-1 text-[9px] uppercase tracking-wider text-[#8b79f7] font-bold">{job.source_connection.type}</span>
								{/if}
								→ 
								{job.destination_connection?.name || 'Unknown'}
								{#if job.destination_connection?.type}
									<span class="ml-1 text-[9px] uppercase tracking-wider text-[#8b79f7] font-bold">{job.destination_connection.type}</span>
								{/if}
							</span>
						</div>
						<div class="flex items-center gap-3">
							<Clock class="size-4 shrink-0 text-white/30" />
							<span
								>{job.last_run_at ? new Date(job.last_run_at).toLocaleString() : 'Never run'}</span
							>
						</div>
					</div>

					<div class="mt-8 flex items-center justify-end gap-3 border-t border-white/5 pt-4">
						<button
							class="flex items-center gap-1.5 rounded-full bg-white/5 px-4 py-2 text-xs font-medium text-white transition-colors hover:bg-[#8b79f7]"
							onclick={() => goto(`/jobs/${job.id}`)}
						>
							<Server class="size-3.5" />
							Details
						</button>
						<button
							class="flex items-center gap-1.5 rounded-full bg-white/5 px-4 py-2 text-xs font-medium text-rose-400 transition-colors hover:bg-rose-500 hover:text-white"
							onclick={() => openDeleteDialog(job)}
						>
							<Trash2 class="size-3.5" />
							Delete
						</button>
					</div>
				</div>
			{/each}
		</div>
	{/if}
</div>

<!-- Delete Confirmation -->
<Dialog bind:open={showDeleteDialog}>
	<DialogContent class="sm:max-w-md">
		<DialogHeader>
			<DialogTitle>Delete Job</DialogTitle>
			<DialogDescription>
				Are you sure you want to delete "{deletingJob?.name}"? All executions history will be lost.
			</DialogDescription>
		</DialogHeader>
		<DialogFooter>
			<Button
				variant="ghost"
				onclick={() => {
					showDeleteDialog = false;
					deletingJob = null;
				}}>Cancel</Button
			>
			<Button variant="destructive" onclick={handleDelete} disabled={deleting}>
				{deleting ? 'Deleting...' : 'Delete'}
			</Button>
		</DialogFooter>
	</DialogContent>
</Dialog>

<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { apiGet } from '$lib/api';
	import type { DashboardStats, Job, Execution } from '$lib/types';
	import {
		ChevronLeft,
		ChevronRight,
		ChevronDown,
		MoreHorizontal,
		Activity,
		CheckCircle2,
		XCircle,
		ArrowRight,
		Loader2,
		Database
	} from '@lucide/svelte';

	import * as Chart from '$lib/components/ui/chart/index.js';
	import * as Select from '$lib/components/ui/select/index.js';
	import { scaleUtc } from 'd3-scale';
	import { curveNatural } from 'd3-shape';
	import { Area, AreaChart, LinearGradient } from 'layerchart';

	let stats = $state<DashboardStats | null>(null);
	let jobs = $state<Job[]>([]);
	let recentExecutions = $state<Execution[]>([]);
	let totalConnections = $state(0);
	let loading = $state(true);
	let selectedRange = $state('week');

	let chartData = $derived(
		stats?.trend_7_days?.map((t) => ({
			date: new Date(t.date),
			success: t.success,
			failed: t.failed
		})) || []
	);

	let total24h = $derived((stats?.jobs_success_24h || 0) + (stats?.jobs_failed_24h || 0));
	let successPct = $derived(total24h > 0 ? ((stats?.jobs_success_24h || 0) / total24h) * 100 : 0);
	let failedPct = $derived(total24h > 0 ? ((stats?.jobs_failed_24h || 0) / total24h) * 100 : 0);

	const chartConfig = {
		success: { label: 'Success', color: '#00e6a8' },
		failed: { label: 'Failed', color: '#8b79f7' }
	} satisfies Chart.ChartConfig;

	async function loadStats() {
		try {
			stats = await apiGet<DashboardStats>(`/dashboard/stats?range=${selectedRange}`);
		} catch (e) {
			console.error('Failed to load stats', e);
		}
	}

	onMount(async () => {
		try {
			const [statsData, jobsData, execsData, connData] = await Promise.all([
				apiGet<DashboardStats>(`/dashboard/stats?range=${selectedRange}`),
				apiGet<any>('/jobs'),
				apiGet<Execution[]>('/executions?limit=10'),
				apiGet<{ total: number }>('/connections?per_page=1')
			]);
			stats = statsData;
			jobs = jobsData?.data || [];
			recentExecutions = execsData || [];
			totalConnections = connData?.total || 0;
		} catch (e) {
			console.error('Failed to load dashboard data', e);
		} finally {
			loading = false;
		}
	});

	function formatTime(dateStr: string | null): string {
		if (!dateStr) return '-';
		const d = new Date(dateStr);
		const now = new Date();
		const diffMs = now.getTime() - d.getTime();
		const diffMins = Math.floor(diffMs / 60000);
		if (diffMins < 1) return 'Just now';
		if (diffMins < 60) return `${diffMins}m ago`;
		const diffHours = Math.floor(diffMins / 60);
		if (diffHours < 24) return `${diffHours}h ago`;
		const diffDays = Math.floor(diffHours / 24);
		if (diffDays < 7) return `${diffDays}d ago`;
		return d.toLocaleDateString();
	}
</script>

{#if loading}
	<div class="flex h-full min-h-[60vh] items-center justify-center">
		<Loader2 class="size-10 animate-spin text-[#8b79f7]" />
	</div>
{:else}
	<div class="mx-auto space-y-8 p-4 pt-4 sm:p-6 lg:p-8">
		<div class="mb-4 flex items-center justify-between">
			<div>
				<h1 class="text-2xl font-bold tracking-tight text-white">Dashboard Overview</h1>
				<p class="mt-1 text-sm text-gray-400">Here's what's happening with your sync jobs</p>
			</div>
		</div>
		<div class="grid h-full grid-cols-12 gap-8 pt-4">
			<!-- Top Row -->
			<div class="col-span-12 flex flex-col gap-4 lg:col-span-4">
				<h2 class="px-2 text-sm font-semibold text-white">Jobs Overview</h2>
				<div
					class="flex min-h-[220px] items-center rounded-[2rem] border border-white/5 bg-[#1e1c2a] p-8 shadow-xl"
				>
					<div class="relative h-32 w-32 shrink-0">
						<!-- SVG Donut Chart -->
						<svg viewBox="0 0 36 36" class="h-full w-full -rotate-90">
							<path
								class="text-[#2a273b]"
								stroke-width="3"
								stroke="currentColor"
								fill="none"
								d="M18 2.0845 a 15.9155 15.9155 0 0 1 0 31.831 a 15.9155 15.9155 0 0 1 0 -31.831"
							/>
							<path
								class="text-[#8b79f7]"
								stroke-dasharray="{successPct}, 100"
								stroke-width="3"
								stroke-linecap="round"
								stroke="currentColor"
								fill="none"
								d="M18 2.0845 a 15.9155 15.9155 0 0 1 0 31.831 a 15.9155 15.9155 0 0 1 0 -31.831"
							/>
							<path
								class="text-[#00e6a8]"
								stroke-dasharray="{failedPct}, 100"
								stroke-dashoffset="-{successPct}"
								stroke-width="3"
								stroke-linecap="round"
								stroke="currentColor"
								fill="none"
								d="M18 2.0845 a 15.9155 15.9155 0 0 1 0 31.831 a 15.9155 15.9155 0 0 1 0 -31.831"
							/>
						</svg>
						<div class="absolute inset-0 flex flex-col items-center justify-center">
							<span class="text-3xl font-bold text-white">{stats?.total_jobs_active ?? 0}</span>
							<span class="mt-1 text-[10px] font-medium tracking-wider text-gray-400 uppercase"
								>Total Jobs</span
							>
						</div>
					</div>

					<div class="ml-8 flex w-full flex-col justify-center gap-6 text-sm">
						<div class="flex w-full items-center justify-between">
							<div class="flex items-center gap-3">
								<div
									class="h-3 w-3 shrink-0 rounded-full bg-[#8b79f7] shadow-[0_0_10px_rgba(139,121,247,0.6)]"
								></div>
								<p class="text-xs font-medium text-gray-400">Success (24h)</p>
							</div>
							<p class="text-base font-bold text-white">{stats?.jobs_success_24h ?? 0}</p>
						</div>
						<div class="flex w-full items-center justify-between">
							<div class="flex items-center gap-3">
								<div
									class="h-3 w-3 shrink-0 rounded-full bg-[#00e6a8] shadow-[0_0_10px_rgba(0,230,168,0.6)]"
								></div>
								<p class="text-xs font-medium text-gray-400">Failed (24h)</p>
							</div>
							<p class="text-base font-bold text-white">{stats?.jobs_failed_24h ?? 0}</p>
						</div>
					</div>
				</div>
			</div>

			<div class="col-span-12 flex flex-col gap-4 lg:col-span-8">
				<div class="flex items-center justify-between px-2">
					<h2 class="text-sm font-semibold text-white">Configured Jobs</h2>
					<div class="flex items-center gap-3">
						<button
							class="flex h-8 w-8 items-center justify-center rounded-full bg-white/5 text-gray-400 transition-colors hover:bg-white/10 hover:text-white"
							><ChevronLeft class="size-4" /></button
						>
						<button
							class="flex h-8 w-8 items-center justify-center rounded-full bg-white/5 text-gray-400 transition-colors hover:bg-white/10 hover:text-white"
							><ChevronRight class="size-4" /></button
						>
						<button
							class="ml-2 flex h-8 w-8 items-center justify-center rounded-full bg-[#8b79f7]/20 text-[#8b79f7] transition-colors hover:bg-[#8b79f7] hover:text-white"
							><ArrowRight class="size-4" /></button
						>
					</div>
				</div>

				<div
					class="custom-scrollbar flex min-h-[220px] items-center gap-6 overflow-x-auto px-4 pt-12 pb-8"
				>
					{#if jobs.length === 0}
						<div
							class="flex h-[160px] w-full items-center justify-center rounded-[2rem] border border-white/5 bg-[#1e1c2a] text-sm text-gray-500"
						>
							No jobs configured yet.
						</div>
					{:else}
						{#each jobs as job, i}
							{@const isPrimary = i % 2 === 1}
							<button
								onclick={() => goto(`/jobs/${job.id}`)}
								class="relative flex h-[160px] min-w-[220px] flex-col items-center justify-end rounded-[2rem] {isPrimary
									? 'z-10 scale-105 bg-[#8b79f7] pb-6 shadow-[0_15px_30px_-5px_rgba(139,121,247,0.4)]'
									: 'border border-white/5 bg-[#1e1c2a] pb-5 shadow-xl transition-transform hover:-translate-y-2'} pt-8 text-left"
							>
								<div
									class="absolute {isPrimary
										? '-top-8 h-16 w-16 bg-white/20'
										: '-top-6 h-12 w-12 bg-white/5'} flex items-center justify-center overflow-hidden rounded-2xl shadow-lg backdrop-blur-md"
								>
									<Database class="size-5 {isPrimary ? 'text-white' : 'text-gray-400'}" />
								</div>
								<h3
									class="text-[15px] font-bold {isPrimary
										? 'text-white'
										: 'text-[#00e6a8]'} mb-1 w-full truncate px-4 text-center"
								>
									{job.name}
								</h3>
								<p
									class="text-[11px] font-medium {isPrimary
										? 'text-white/80'
										: 'text-gray-400'} mb-4 w-full truncate px-4 text-center"
								>
									{job.source_connection?.name || 'Unknown'}
									<ArrowRight class="mx-1 inline-block size-3 opacity-50" />
									{job.destination_connection?.name || 'Unknown'}
								</p>
								<div
									class="text-[10px] font-bold {isPrimary
										? 'bg-white text-[#8b79f7]'
										: 'bg-white/10 text-gray-300'} rounded-full px-4 py-1.5 tracking-wider uppercase"
								>
									{job.status}
								</div>
							</button>
						{/each}
					{/if}
				</div>
			</div>

			<!-- Bottom Row -->
			<div class="col-span-12 mt-2 flex flex-col gap-4 lg:col-span-8">
				<div class="flex items-center justify-between px-2">
					<h2 class="text-sm font-semibold text-white">Execution Analytics</h2>
					<div class="flex items-center gap-6 text-xs font-medium text-gray-400">
						<div class="flex items-center gap-2">
							<div
								class="h-2.5 w-2.5 rounded-full bg-[#00e6a8] shadow-[0_0_8px_rgba(0,230,168,0.5)]"
							></div>
							Success
						</div>
						<div class="flex items-center gap-2">
							<div
								class="h-2.5 w-2.5 rounded-full bg-[#8b79f7] shadow-[0_0_8px_rgba(139,121,247,0.5)]"
							></div>
							Failed
						</div>
						<Select.Root
							type="single"
							value={selectedRange}
							onValueChange={(v) => {
								selectedRange = v as string;
								loadStats();
							}}
						>
							<Select.Trigger
								class="h-7 w-24 rounded-full border-white/10 bg-[#1e1c2a] px-4 py-1.5 text-xs font-semibold text-white uppercase transition-colors outline-none hover:bg-white/10"
							>
								{selectedRange === 'month' ? 'MONTH' : 'WEEK'}
							</Select.Trigger>
							<Select.Content class="border-white/10 bg-[#1e1c2a]">
								<Select.Item
									value="week"
									class="text-xs uppercase focus:bg-white/10 focus:text-white">WEEK</Select.Item
								>
								<Select.Item
									value="month"
									class="text-xs uppercase focus:bg-white/10 focus:text-white">MONTH</Select.Item
								>
							</Select.Content>
						</Select.Root>
					</div>
				</div>
				<!-- Analytics -->
				<div
					class="relative h-[300px] rounded-[2rem] border border-white/5 bg-[#1e1c2a] p-6 shadow-xl"
				>
					<Chart.Container config={chartConfig} class="h-full w-full">
						<AreaChart
							data={chartData}
							x="date"
							xScale={scaleUtc()}
							yPadding={[0, 25]}
							series={[
								{
									key: 'success',
									label: 'Success',
									color: '#00e6a8'
								},
								{
									key: 'failed',
									label: 'Failed',
									color: '#8b79f7'
								}
							]}
							seriesLayout="stack"
							props={{
								xAxis: {
									format: (v: Date) =>
										v.toLocaleDateString('en-US', { month: 'short', day: 'numeric' })
								},
								yAxis: { format: () => '' }
							}}
						>
							{#snippet tooltip()}
								<Chart.Tooltip
									indicator="dot"
									labelFormatter={(v: Date) => {
										return v.toLocaleDateString('en-US', {
											month: 'long',
											day: 'numeric'
										});
									}}
								/>
							{/snippet}
							{#snippet marks({ context })}
								{#each context.series.visibleSeries as s (s.key)}
									<LinearGradient
										stops={[s.color ?? '', 'color-mix(in lch, ' + s.color + ' 5%, transparent)']}
										vertical
									>
										{#snippet children({ gradient })}
											<Area
												seriesKey={s.key}
												curve={curveNatural}
												fillOpacity={0.4}
												line={{ class: 'stroke-2' }}
												motion="tween"
												{...s.props}
												fill={gradient}
											/>
										{/snippet}
									</LinearGradient>
								{/each}
							{/snippet}
						</AreaChart>
					</Chart.Container>
				</div>
			</div>

			<div class="col-span-12 mt-2 flex flex-col gap-4 lg:col-span-4">
				<div class="flex items-center justify-between px-2">
					<h2 class="text-sm font-semibold text-white">Recent Executions</h2>
					<button
						onclick={() => goto('/executions')}
						class="flex items-center gap-1.5 rounded-full border border-white/10 bg-[#1e1c2a] px-4 py-1.5 text-xs text-gray-400 transition-colors hover:bg-white/10 hover:text-white"
						>ALL <ArrowRight class="size-3.5" /></button
					>
				</div>
				<div
					class="flex h-[300px] flex-col gap-5 rounded-[2rem] border border-white/5 bg-[#1e1c2a] p-6 shadow-xl"
				>
					<div class="flex gap-4">
						<div
							class="relative flex-1 overflow-hidden rounded-[1.5rem] border border-blue-400/20 bg-gradient-to-br from-blue-500 to-blue-600 p-5 shadow-[0_10px_20px_-5px_rgba(59,130,246,0.4)]"
						>
							<div
								class="absolute -top-4 -right-4 h-24 w-24 rounded-full bg-white/10 blur-xl"
							></div>
							<h4 class="relative z-10 text-2xl font-bold text-white">
								{stats?.jobs_running_now ?? 0}
							</h4>
							<p class="relative z-10 mt-1 text-xs font-medium text-blue-100">Running Now</p>
						</div>
						<div
							class="relative flex-1 overflow-hidden rounded-[1.5rem] border border-teal-300/20 bg-gradient-to-br from-[#00e6a8] to-teal-500 p-5 shadow-[0_10px_20px_-5px_rgba(0,230,168,0.4)]"
						>
							<div
								class="absolute -top-4 -right-4 h-24 w-24 rounded-full bg-white/20 blur-xl"
							></div>
							<h4 class="relative z-10 text-2xl font-bold text-teal-950">{totalConnections}</h4>
							<p class="relative z-10 mt-1 text-xs font-medium text-teal-900">Connections</p>
						</div>
					</div>

					<div
						class="custom-scrollbar relative mt-2 flex flex-1 flex-col gap-3 overflow-y-auto pr-2"
					>
						{#if recentExecutions.length === 0}
							<div class="flex h-full items-center justify-center text-sm text-gray-500">
								No recent executions
							</div>
						{:else}
							{#each recentExecutions.slice(0, 4) as exec}
								<button
									onclick={() => goto(`/jobs/${exec.job_id}`)}
									class="flex items-center gap-4 rounded-[1rem] border border-white/5 bg-white/5 p-3.5 text-left transition-colors hover:bg-white/10"
								>
									<div
										class="flex h-8 w-8 shrink-0 items-center justify-center rounded-full {exec.status ===
										'success'
											? 'bg-[#00e6a8]/20'
											: exec.status === 'failed'
												? 'bg-rose-500/20'
												: 'bg-blue-500/20'}"
									>
										{#if exec.status === 'success'}
											<CheckCircle2 class="size-4 text-[#00e6a8]" />
										{:else if exec.status === 'failed'}
											<XCircle class="size-4 text-rose-500" />
										{:else}
											<Activity class="size-4 text-blue-400" />
										{/if}
									</div>
									<div class="min-w-0 flex-1">
										<p class="truncate text-sm font-semibold text-white">{exec.job_name}</p>
										<p class="mt-0.5 text-xs text-gray-400">{formatTime(exec.started_at)}</p>
									</div>
								</button>
							{/each}
						{/if}
					</div>
				</div>
			</div>
		</div>
	</div>
{/if}

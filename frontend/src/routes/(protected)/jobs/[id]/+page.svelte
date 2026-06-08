<script lang="ts">
	import { page } from '$app/stores';
	import { goto } from '$app/navigation';
	import { onMount, onDestroy } from 'svelte';
	import { apiGet, apiPost, apiPut, apiPatch, apiDelete, API_BASE } from '$lib/api';
	import type { Job, Execution } from '$lib/types';
	import { Card, CardContent, CardHeader, CardTitle } from '$lib/components/ui/card';
	import { Button } from '$lib/components/ui/button';
	import { Badge } from '$lib/components/ui/badge';
	import { Input } from '$lib/components/ui/input';
	import { Label } from '$lib/components/ui/label';
	import {
		Table,
		TableBody,
		TableCell,
		TableHead,
		TableHeader,
		TableRow
	} from '$lib/components/ui/table';
	import {
		Dialog,
		DialogContent,
		DialogHeader,
		DialogTitle,
		DialogDescription,
		DialogFooter
	} from '$lib/components/ui/dialog';
	import {
		Select,
		SelectContent,
		SelectItem,
		SelectTrigger,
		SelectValue
	} from '$lib/components/ui/select';
	import {
		Play,
		ToggleLeft,
		ToggleRight,
		Pencil,
		Trash2,
		Loader2,
		CheckCircle2,
		XCircle,
		Activity,
		Clock,
		ArrowRight,
		Database,
		StopCircle,
		Calendar as CalendarIcon,
		Globe,
		MessageCircle,
		Bell
	} from '@lucide/svelte';
	import { getCronDescription, CRON_PRESETS, TIMEZONES } from '$lib/stores/wizard.svelte';

	let jobId = $page.params.id;

	interface JobDetail extends Job {
		source_table?: string;
		destination_table?: string;
		sync_mode?: string;
		field_mapping?: string;
		schedule_type?: string;
		schedule_config?: string | Record<string, unknown>;
		timezone?: string;
		retry_count?: number;
		retry_delay?: number;
		created_by?: string;
		creator?: { email: string; full_name: string };
		source_connection?: { id: string; name: string; type: string; database_name: string };
		destination_connection?: { id: string; name: string; type: string; database_name: string };
	}

	interface PaginatedResponse<T> {
		data: T[];
		total: number;
		page: number;
		page_size: number;
	}

	let job = $state<JobDetail | null>(null);
	let executions = $state<Execution[]>([]);
	let execTotal = $state(0);
	let execPage = $state(1);
	let execPageSize = $state(20);
	let loading = $state(true);
	let error = $state<string | null>(null);

	let activeTab = $state<'overview' | 'history' | 'config'>('overview');

	let filterStatus = $state<string>('');
	let filterFrom = $state<string>('');
	let filterTo = $state<string>('');

	let showExecModal = $state(false);
	let selectedExec = $state<Execution | null>(null);

	let showDeleteDialog = $state(false);
	let deleting = $state(false);

	let running = $state(false);
	let cancelling = $state(false);

	let isScheduleModalOpen = $state(false);
	let savingSchedule = $state(false);
	let editingSchedule = $state({
		type: 'interval',
		intervalValue: 30,
		intervalUnit: 'minutes',
		cronExpression: '',
		oneTimeDate: '',
		oneTimeTime: '',
		timezone: 'UTC'
	});

	function openScheduleModal() {
		if (!job) return;
		if (job.schedule_type) {
			editingSchedule.type = job.schedule_type;
			let sc: any = null;
			if (job.schedule_config) {
				try {
					sc = typeof job.schedule_config === 'string' ? JSON.parse(job.schedule_config) : job.schedule_config;
				} catch (e) {
					console.error("Failed to parse schedule config", e);
				}
			}
			
			if (job.schedule_type === 'interval') {
				editingSchedule.intervalValue = sc?.value || 30;
				editingSchedule.intervalUnit = sc?.unit || 'minutes';
			} else if (job.schedule_type === 'cron') {
				editingSchedule.cronExpression = sc?.expression || '';
			} else if (job.schedule_type === 'one-time' || job.schedule_type === 'one_time') {
				editingSchedule.type = 'one-time';
				if (sc?.run_at) {
					const d = new Date(sc.run_at);
					editingSchedule.oneTimeDate = d.toISOString().split('T')[0];
					editingSchedule.oneTimeTime = d.toTimeString().split(' ')[0].substring(0, 5);
				} else {
					editingSchedule.oneTimeDate = sc?.date || '';
					editingSchedule.oneTimeTime = sc?.time || '';
				}
			}
		} else {
			editingSchedule.type = 'interval';
		}
		editingSchedule.timezone = job.timezone || 'UTC';
		isScheduleModalOpen = true;
	}

	async function saveSchedule() {
		savingSchedule = true;
		let schedule_config = {};
		if (editingSchedule.type === 'interval') {
			schedule_config = { value: Number(editingSchedule.intervalValue), unit: editingSchedule.intervalUnit };
		} else if (editingSchedule.type === 'cron') {
			schedule_config = { expression: editingSchedule.cronExpression };
		} else if (editingSchedule.type === 'one-time') {
			schedule_config = { date: editingSchedule.oneTimeDate, time: editingSchedule.oneTimeTime };
		}
		
		try {
			await apiPut(`/jobs/${jobId}`, {
				schedule_type: editingSchedule.type === 'one-time' ? 'one_time' : editingSchedule.type,
				schedule_config: JSON.stringify(schedule_config),
				timezone: editingSchedule.timezone
			});
			toast.success('Schedule updated successfully');
			isScheduleModalOpen = false;
			await loadJob();
		} catch (err: any) {
			toast.error(err.message || 'Failed to update schedule');
		} finally {
			savingSchedule = false;
		}
	}

	let isNotifModalOpen = $state(false);
	let savingNotif = $state(false);
	let editingNotif = $state({
		success: false,
		failed: false,
		channels: [] as string[]
	});

	function openNotifModal() {
		if (!job) return;
		editingNotif.success = job.notify_on_success || false;
		editingNotif.failed = job.notify_on_failed || false;
		editingNotif.channels = (job.notification_channels || '').split(',').filter(Boolean);
		isNotifModalOpen = true;
	}

	async function saveNotifications() {
		savingNotif = true;
		try {
			await apiPut(`/jobs/${jobId}`, {
				notify_on_success: editingNotif.success,
				notify_on_failed: editingNotif.failed,
				notification_channels: editingNotif.channels.join(',')
			});
			toast.success('Notifications updated successfully');
			isNotifModalOpen = false;
			await loadJob();
		} catch (err: any) {
			toast.error(err.message || 'Failed to update notifications');
		} finally {
			savingNotif = false;
		}
	}

	let logPollInterval: ReturnType<typeof setInterval> | null = null;

	function openExecModal(exec: Execution) {
		selectedExec = exec;
		showExecModal = true;
		
		if (exec.status === 'running') {
			logPollInterval = setInterval(async () => {
				try {
					const res = await apiGet<Execution>(`/executions/${exec.id}`);
					if (selectedExec && selectedExec.id === exec.id) {
						selectedExec = res;
						if (res.status !== 'running' && logPollInterval) {
							clearInterval(logPollInterval);
							logPollInterval = null;
						}
					}
				} catch (e) {
					console.error('Failed to poll execution', e);
				}
			}, 2000);
		}
	}

	$effect(() => {
		if (!showExecModal && logPollInterval) {
			clearInterval(logPollInterval);
			logPollInterval = null;
		}
	});

	import { toast } from 'svelte-sonner';

	function formatTime(dateStr: string | null): string {
		if (!dateStr) return '-';
		const d = new Date(dateStr);
		const now = new Date();
		const diffMs = now.getTime() - d.getTime();
		
		if (diffMs < 0) {
			// Future date
			const absDiffMins = Math.floor(Math.abs(diffMs) / 60000);
			if (absDiffMins < 1) return 'In a few seconds';
			if (absDiffMins < 60) return `In ${absDiffMins}m`;
			const absDiffHours = Math.floor(absDiffMins / 60);
			if (absDiffHours < 24) return `In ${absDiffHours}h`;
			const absDiffDays = Math.floor(absDiffHours / 24);
			if (absDiffDays < 7) return `In ${absDiffDays}d`;
			return d.toLocaleString();
		} else {
			// Past date
			const diffMins = Math.floor(diffMs / 60000);
			if (diffMins < 1) return 'Just now';
			if (diffMins < 60) return `${diffMins}m ago`;
			const diffHours = Math.floor(diffMins / 60);
			if (diffHours < 24) return `${diffHours}h ago`;
			const diffDays = Math.floor(diffHours / 24);
			if (diffDays < 7) return `${diffDays}d ago`;
			return d.toLocaleString();
		}
	}

	let currentTime = $state(Date.now());

	$effect(() => {
		const hasRunning = executions.some(e => e.status === 'running') || (selectedExec && selectedExec.status === 'running');
		let interval: ReturnType<typeof setInterval>;
		if (hasRunning) {
			interval = setInterval(() => {
				currentTime = Date.now();
			}, 1000);
		}
		return () => {
			if (interval) clearInterval(interval);
		};
	});

	function formatDuration(startedAt: string, finishedAt: string | null, status?: string): string {
		const start = new Date(startedAt).getTime();
		let end = finishedAt ? new Date(finishedAt).getTime() : 0;
		
		if (status === 'running' && !finishedAt) {
			end = currentTime;
		} else if (!finishedAt) {
			return '-';
		}
		
		const ms = Math.max(0, end - start);
		if (ms < 1000) return `${ms}ms`;
		if (ms < 60000) return `${Math.floor(ms / 1000)}s`;
		const mins = Math.floor(ms / 60000);
		const secs = Math.floor((ms % 60000) / 1000);
		return `${mins}m ${secs}s`;
	}

	function formatFullDate(dateStr: string | null): string {
		if (!dateStr) return '-';
		return new Date(dateStr).toLocaleString();
	}

	function formatJSON(val: any): string {
		if (!val) return 'N/A';
		try {
			const parsed = typeof val === 'string' ? JSON.parse(val) : val;
			return JSON.stringify(parsed, null, 2);
		} catch {
			return String(val);
		}
	}

	function statusVariant(status: string) {
		switch (status) {
			case 'success':
				return 'default' as const;
			case 'failed':
				return 'destructive' as const;
			case 'running':
				return 'default' as const;
			case 'cancelled':
				return 'outline' as const;
			case 'active':
				return 'default' as const;
			case 'inactive':
				return 'secondary' as const;
			case 'error':
				return 'destructive' as const;
			case 'draft':
				return 'secondary' as const;
			default:
				return 'secondary' as const;
		}
	}

	const hasRunningExecution = $derived(executions.some((e) => e.status === 'running'));

	async function loadJob() {
		try {
			job = await apiGet<JobDetail>(`/jobs/${jobId}`);
		} catch (e) {
			throw e;
		}
	}

	async function loadExecutions() {
		try {
			const params = new URLSearchParams({
				page: String(execPage),
				page_size: String(execPageSize)
			});
			if (filterStatus) params.set('status', filterStatus);
			if (filterFrom) params.set('from_date', filterFrom);
			if (filterTo) params.set('to_date', filterTo);

			const res = await apiGet<PaginatedResponse<Execution>>(`/jobs/${jobId}/executions?${params}`);
			executions = res.data || [];
			execTotal = res.total || 0;
		} catch (e) {
			console.error('Failed to load executions', e);
		}
	}

	onMount(async () => {
		try {
			await loadJob();
			await loadExecutions();
		} catch (e) {
			error = e instanceof Error ? e.message : 'Failed to load job';
		} finally {
			loading = false;
		}
		connectSSE();
	});

	onDestroy(() => {
		if (eventSource) eventSource.close();
	});

	let eventSource: EventSource | null = null;

	async function connectSSE() {
		const mainToken = localStorage.getItem('auth_token');
		if (!mainToken) return;

		// Fetch a short-lived SSE-specific token to avoid exposing the main auth token in the URL
		let sseToken = mainToken;
		try {
			const res = await fetch(`${API_BASE}/auth/sse-token`, {
				method: 'POST',
				headers: { Authorization: `Bearer ${mainToken}` }
			});
			if (res.ok) {
				const data = await res.json();
				if (data.token) sseToken = data.token;
			}
		} catch {
			// Fall back to main token if SSE token endpoint fails
		}

		const url = `${API_BASE}/events?token=${sseToken}`;
		const es = new EventSource(url);
		eventSource = es;

		es.addEventListener('job_update', (e: MessageEvent) => {
			try {
				const data = JSON.parse(e.data);
				if (data.job_id === Number(jobId)) {
					loadJob();
					loadExecutions();
					if (data.status === 'completed' || data.status === 'success') {
						toast.success('Job execution completed successfully');
					} else if (data.status === 'failed') {
						toast.error('Job execution failed');
					}
				}
			} catch (err) {
				console.error('SSE parse error', err);
			}
		});

		es.onerror = () => {
			es.close();
			setTimeout(connectSSE, 3000);
		};
	}

	async function runNow() {
		running = true;
		try {
			await apiPost(`/jobs/${jobId}/run-now`, {});
			toast.success('Job started');
			await loadExecutions();
		} catch (e) {
			toast.error(e instanceof Error ? e.message : 'Failed to run job');
		} finally {
			running = false;
		}
	}

	async function toggleJob() {
		if (!job) return;
		try {
			await apiPatch(`/jobs/${jobId}/toggle`, {});
			job = { ...job, status: job.status === 'active' ? 'inactive' : 'active' };
			toast.success(`Job ${job.status === 'active' ? 'enabled' : 'disabled'}`);
		} catch (e) {
			toast.error(e instanceof Error ? e.message : 'Failed to toggle job');
		}
	}

	async function handleDelete() {
		deleting = true;
		try {
			await apiDelete(`/jobs/${jobId}?confirm=true`);
			toast.success('Job deleted');
			goto('/jobs');
		} catch (e) {
			toast.error(e instanceof Error ? e.message : 'Failed to delete job');
		} finally {
			deleting = false;
			showDeleteDialog = false;
		}
	}

	async function cancelExecution(execId: number) {
		cancelling = true;
		try {
			await apiPost(`/executions/${execId}/cancel`, {});
			toast.success('Execution cancelled');
			await loadExecutions();
		} catch (e) {
			toast.error(e instanceof Error ? e.message : 'Failed to cancel execution');
		} finally {
			cancelling = false;
		}
	}



	function goToPage(p: number) {
		execPage = p;
		loadExecutions();
	}

	function applyFilters() {
		execPage = 1;
		loadExecutions();
	}

	function clearFilters() {
		filterStatus = '';
		filterFrom = '';
		filterTo = '';
		execPage = 1;
		loadExecutions();
	}

	const totalPages = $derived(Math.max(1, Math.ceil(execTotal / execPageSize)));

	const totalExecs = $derived(executions.length);
	const successCount = $derived(executions.filter((e) => e.status === 'success').length);
	const failedCount = $derived(executions.filter((e) => e.status === 'failed').length);
	const successRate = $derived(
		totalExecs > 0 ? Math.round((successCount / Math.max(1, successCount + failedCount)) * 100) : 0
	);

	const parsedFieldMapping = $derived.by(() => {
		if (!job?.field_mapping) return null;
		try {
			const parsed = typeof job.field_mapping === 'string' ? JSON.parse(job.field_mapping) : job.field_mapping;
			if (Array.isArray(parsed)) {
				return { [job.source_table || 'Default Mapping']: parsed };
			} else if (typeof parsed === 'object' && parsed !== null) {
				return parsed;
			}
			return null;
		} catch {
			return null;
		}
	});

	const tabs: { key: typeof activeTab; label: string }[] = [
		{ key: 'overview', label: 'Overview' },
		{ key: 'history', label: 'Execution History' },
		{ key: 'config', label: 'Configuration' }
	];
</script>

{#if loading}
	<div class="flex min-h-[60vh] items-center justify-center">
		<Loader2 class="text-muted-foreground size-8 animate-spin" />
	</div>
{:else if error}
	<div class="flex min-h-[60vh] items-center justify-center">
		<div class="text-center">
			<XCircle class="mx-auto mb-3 size-12 text-red-500" />
			<p class="text-foreground mb-2 text-lg font-medium">Failed to load job</p>
			<p class="text-muted-foreground mb-4 text-sm">{error}</p>
			<Button onclick={() => window.location.reload()}>Retry</Button>
		</div>
	</div>
{:else if job}
	<div class="mx-auto space-y-6 p-4 sm:p-6 lg:p-8">
		<!-- Header -->
		<div class="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
			<div class="space-y-1">
				<div class="flex items-center gap-3">
					<h1 class="text-foreground text-2xl font-bold tracking-tight">{job.name}</h1>
					<Badge variant={statusVariant(job.status)} class="capitalize">{job.status}</Badge>
				</div>
				<div class="text-muted-foreground flex flex-wrap items-center gap-x-4 gap-y-1 text-sm">
					<span class="flex items-center gap-1.5">
						<Clock class="size-3.5" />
						Last Run: {formatFullDate(job.last_run_at)}
					</span>
					<span class="flex items-center gap-1.5">
						<Activity class="size-3.5" />
						Next Run: {formatFullDate(job.next_run_at)}
					</span>
					<span class="flex items-center gap-1.5">
						<Database class="size-3.5" />
						{job.source_connection?.name ?? 'Source'}
						<ArrowRight class="size-3" />
						{job.destination_connection?.name ?? 'Target'}
					</span>
				</div>
			</div>
			<div class="flex flex-wrap items-center gap-2">
				<Button onclick={runNow} disabled={running} size="sm">
					{#if running}
						<Loader2 class="mr-1.5 size-3.5 animate-spin" />
					{:else}
						<Play class="mr-1.5 size-3.5" />
					{/if}
					Run Now
				</Button>
				<Button
					variant="outline"
					onclick={toggleJob}
					size="sm"
					title={job.status === 'active' ? 'Disable' : 'Enable'}
				>
					{#if job.status === 'active'}
						<ToggleLeft class="mr-1.5 size-3.5" />
					{:else}
						<ToggleRight class="mr-1.5 size-3.5" />
					{/if}
					{job.status === 'active' ? 'Disable' : 'Enable'}
				</Button>
				<Button variant="outline" onclick={() => goto(`/jobs/${jobId}/edit`)} size="sm">
					<Pencil class="mr-1.5 size-3.5" />
					Edit
				</Button>
				<Button variant="destructive" onclick={() => (showDeleteDialog = true)} size="sm">
					<Trash2 class="mr-1.5 size-3.5" />
					Delete
				</Button>
			</div>
		</div>

		<!-- Tabs -->
		<div class="bg-muted flex w-fit gap-1 rounded-lg p-1" role="tablist">
			{#each tabs as tab}
				<button
					role="tab"
					aria-selected={activeTab === tab.key}
					onclick={() => (activeTab = tab.key)}
					class="aria-selected:bg-background aria-selected:text-foreground text-muted-foreground rounded-md px-3 py-1.5 text-sm font-medium transition-colors aria-selected:shadow-sm"
					>{tab.label}</button
				>
			{/each}
		</div>

		<!-- Tab: Overview -->
		{#if activeTab === 'overview'}
			<div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
				<Card>
					<CardHeader class="flex flex-row items-center justify-between pb-2">
						<CardTitle class="text-muted-foreground text-sm font-medium">Total Executions</CardTitle
						>
						<div class="rounded-lg bg-blue-100 p-2 dark:bg-blue-900/30">
							<Activity class="size-4 text-blue-600 dark:text-blue-400" />
						</div>
					</CardHeader>
					<CardContent>
						<div class="text-foreground text-2xl font-bold">{execTotal}</div>
					</CardContent>
				</Card>
				<Card>
					<CardHeader class="flex flex-row items-center justify-between pb-2">
						<CardTitle class="text-muted-foreground text-sm font-medium">Success</CardTitle>
						<div class="rounded-lg bg-emerald-100 p-2 dark:bg-emerald-900/30">
							<CheckCircle2 class="size-4 text-emerald-600 dark:text-emerald-400" />
						</div>
					</CardHeader>
					<CardContent>
						<div class="text-foreground text-2xl font-bold">{successCount}</div>
					</CardContent>
				</Card>
				<Card>
					<CardHeader class="flex flex-row items-center justify-between pb-2">
						<CardTitle class="text-muted-foreground text-sm font-medium">Failed</CardTitle>
						<div class="rounded-lg bg-red-100 p-2 dark:bg-red-900/30">
							<XCircle class="size-4 text-red-600 dark:text-red-400" />
						</div>
					</CardHeader>
					<CardContent>
						<div class="text-foreground text-2xl font-bold">{failedCount}</div>
					</CardContent>
				</Card>
				<Card>
					<CardHeader class="flex flex-row items-center justify-between pb-2">
						<CardTitle class="text-muted-foreground text-sm font-medium">Success Rate</CardTitle>
						<div class="rounded-lg bg-purple-100 p-2 dark:bg-purple-900/30">
							<Activity class="size-4 text-purple-600 dark:text-purple-400" />
						</div>
					</CardHeader>
					<CardContent>
						<div class="text-foreground text-2xl font-bold">{successRate}%</div>
					</CardContent>
				</Card>
			</div>

			<div class="grid gap-6 lg:grid-cols-2">
				<Card>
					<CardHeader>
						<CardTitle class="text-sm font-medium">Job Details</CardTitle>
					</CardHeader>
					<CardContent>
						<div class="space-y-3 text-sm">
							<div class="flex justify-between">
								<span class="text-muted-foreground">Source Connection</span>
								<span class="font-medium">
									{job.source_connection?.name ?? 'N/A'}
									{#if job.source_connection?.type}
										<span class="ml-2 rounded bg-white/10 px-1.5 py-0.5 text-[10px] font-bold uppercase text-[#8b79f7]">{job.source_connection.type}</span>
									{/if}
									{#if job.source_connection?.database_name}
										<span class="text-muted-foreground ml-1 text-xs font-normal">({job.source_connection.database_name})</span>
									{/if}
								</span>
							</div>
							<div class="flex justify-between">
								<span class="text-muted-foreground">Source Table</span>
								<span class="font-medium">{job.source_table ?? 'N/A'}</span>
							</div>
							<div class="flex justify-between">
								<span class="text-muted-foreground">Target Connection</span>
								<span class="font-medium">
									{job.destination_connection?.name ?? 'N/A'}
									{#if job.destination_connection?.type}
										<span class="ml-2 rounded bg-white/10 px-1.5 py-0.5 text-[10px] font-bold uppercase text-[#8b79f7]">{job.destination_connection.type}</span>
									{/if}
									{#if job.destination_connection?.database_name}
										<span class="text-muted-foreground ml-1 text-xs font-normal">({job.destination_connection.database_name})</span>
									{/if}
								</span>
							</div>
							<div class="flex justify-between">
								<span class="text-muted-foreground">Target Table</span>
								<span class="font-medium">{job.destination_table ?? 'N/A'}</span>
							</div>
							<div class="flex justify-between">
								<span class="text-muted-foreground">Sync Mode</span>
								<span class="font-medium capitalize">{job.sync_mode ?? 'N/A'}</span>
							</div>
						</div>
					</CardContent>
				</Card>
				<Card>
					<CardHeader class="flex flex-row items-center justify-between">
						<CardTitle class="text-sm font-medium">Schedule</CardTitle>
						<Button variant="outline" size="sm" onclick={openScheduleModal}>
							<Pencil class="size-3 mr-2" /> Edit Schedule
						</Button>
					</CardHeader>
					<CardContent>
						<div class="space-y-3 text-sm">
							<div class="flex justify-between">
								<span class="text-muted-foreground">Type</span>
								<span class="font-medium capitalize">{job.schedule_type || '-'}</span>
							</div>
							<div class="flex justify-between">
								<span class="text-muted-foreground">Config</span>
								<span class="font-medium">
									{#if job.schedule_type === 'interval'}
										{@const sc = typeof job.schedule_config === 'string' ? JSON.parse(job.schedule_config) : job.schedule_config}
										{sc?.value ?? '-'} {sc?.unit ?? '-'}
									{:else if job.schedule_type === 'cron'}
										{@const sc = typeof job.schedule_config === 'string' ? JSON.parse(job.schedule_config) : job.schedule_config}
										{sc?.expression ?? '-'}
									{:else if job.schedule_type === 'one-time'}
										{@const sc = typeof job.schedule_config === 'string' ? JSON.parse(job.schedule_config) : job.schedule_config}
										{sc?.date ?? '-'} {sc?.time ?? '-'}
									{:else}
										-
									{/if}
								</span>
							</div>
							<div class="flex justify-between">
								<span class="text-muted-foreground">Created</span>
								<span class="font-medium">{formatFullDate(job.created_at)}</span>
							</div>
							<div class="flex justify-between">
								<span class="text-muted-foreground">Updated</span>
								<span class="font-medium">{formatFullDate(job.updated_at)}</span>
							</div>
						</div>
					</CardContent>
				</Card>
			</div>

			<!-- Tab: Execution History -->
		{:else if activeTab === 'history'}
			<Card>
				<CardHeader>
					<div class="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
						<CardTitle class="text-sm font-medium">Execution History</CardTitle>
						<div class="flex flex-wrap items-end gap-2">
							<div class="space-y-1">
								<label for="filter-status" class="text-muted-foreground text-xs">Status</label>
								<Select
									type="single"
									value={filterStatus}
									onValueChange={(v: string) => {
										filterStatus = v ?? '';
									}}
								>
									<SelectTrigger id="filter-status" class="h-8 w-28 text-xs"
										><SelectValue placeholder="All" /></SelectTrigger
									>
									<SelectContent class="p-2">
										<SelectItem value="">All</SelectItem>
										<SelectItem value="success">Success</SelectItem>
										<SelectItem value="failed">Failed</SelectItem>
										<SelectItem value="running">Running</SelectItem>
										<SelectItem value="cancelled">Cancelled</SelectItem>
									</SelectContent>
								</Select>
							</div>
							<div class="space-y-1">
								<label for="filter-from" class="text-muted-foreground text-xs">From</label>
								<Input id="filter-from" type="date" bind:value={filterFrom} class="h-8 w-36 text-xs" />
							</div>
						<div class="space-y-1">
								<label for="filter-to" class="text-muted-foreground text-xs">To</label>
								<Input id="filter-to" type="date" bind:value={filterTo} class="h-8 w-36 text-xs" />
							</div>
							<Button size="sm" onclick={applyFilters} class="h-8 text-xs">Apply</Button>
							<Button size="sm" variant="ghost" onclick={clearFilters} class="h-8 text-xs"
								>Clear</Button
							>
						</div>
					</div>
				</CardHeader>
				<CardContent class="p-0">
					{#if executions.length === 0}
						<p class="text-muted-foreground px-4 pb-4 text-sm">No executions yet</p>
					{:else}
						<Table>
							<TableHeader>
								<TableRow>
									<TableHead>Status</TableHead>
									<TableHead>Triggered By</TableHead>
									<TableHead class="hidden sm:table-cell">Started At</TableHead>
									<TableHead class="hidden md:table-cell">Duration</TableHead>
									<TableHead class="text-right">Rows</TableHead>
									<TableHead class="text-right">Actions</TableHead>
								</TableRow>
							</TableHeader>
							<TableBody>
								{#each executions as exec}
									<TableRow
										class="hover:bg-muted/50 cursor-pointer"
										onclick={() => openExecModal(exec)}
									>
										<TableCell>
											<Badge
												variant={statusVariant(exec.status)}
												class="capitalize {exec.status === 'running' ? 'animate-pulse' : ''}"
											>
												{exec.status}
											</Badge>
										</TableCell>
										<TableCell class="text-xs">System</TableCell>
										<TableCell class="hidden text-xs sm:table-cell"
											>{formatTime(exec.started_at)}</TableCell
										>
										<TableCell class="hidden text-xs md:table-cell"
											>{formatDuration(exec.started_at, exec.finished_at, exec.status)}</TableCell
										>
										<TableCell class="text-right text-xs">{exec.rows_processed ?? '-'}</TableCell>
										<TableCell class="text-right">
											{#if exec.status === 'running'}
												<Button
													variant="ghost"
													size="icon-xs"
													title="Cancel execution"
													disabled={cancelling}
													onclick={(e) => {
														e.stopPropagation();
														cancelExecution(exec.id);
													}}
												>
													<StopCircle class="text-destructive size-3.5" />
												</Button>
											{/if}
										</TableCell>
									</TableRow>
								{/each}
							</TableBody>
						</Table>

						<!-- Pagination -->
						<div class="flex items-center justify-between border-t px-4 py-3">
							<p class="text-muted-foreground text-xs">
								Page {execPage} of {totalPages} ({execTotal} total)
							</p>
							<div class="flex items-center gap-1">
								<Button
									variant="outline"
									size="sm"
									disabled={execPage <= 1}
									onclick={() => goToPage(execPage - 1)}
									class="h-8 text-xs">Prev</Button
								>
								<Button
									variant="outline"
									size="sm"
									disabled={execPage >= totalPages}
									onclick={() => goToPage(execPage + 1)}
									class="h-8 text-xs">Next</Button
								>
							</div>
						</div>
					{/if}
				</CardContent>
			</Card>

			<!-- Tab: Configuration -->
		{:else if activeTab === 'config'}
			<div class="grid gap-6 lg:grid-cols-2">
				<Card>
					<CardHeader>
						<CardTitle class="text-sm font-medium">Source</CardTitle>
					</CardHeader>
					<CardContent>
						<div class="space-y-3 text-sm">
							<div class="flex justify-between">
								<span class="text-muted-foreground">Connection</span>
								<span class="font-medium">
									{job.source_connection?.name ?? 'N/A'}
									{#if job.source_connection?.type}
										<span class="ml-2 rounded bg-white/10 px-1.5 py-0.5 text-[10px] font-bold uppercase text-[#8b79f7]">{job.source_connection.type}</span>
									{/if}
									{#if job.source_connection?.database_name}
										<span class="text-muted-foreground ml-1 text-xs font-normal">({job.source_connection.database_name})</span>
									{/if}
								</span>
							</div>
							<div class="flex justify-between">
								<span class="text-muted-foreground">Connection ID</span>
								<span class="font-mono text-xs">{job.source_connection?.id ?? job.source_connection_id}</span>
							</div>
							<div class="flex justify-between">
								<span class="text-muted-foreground">Table</span>
								<span class="font-medium">{job.source_table ?? 'N/A'}</span>
							</div>
						</div>
					</CardContent>
				</Card>
				<Card>
					<CardHeader>
						<CardTitle class="text-sm font-medium">Destination</CardTitle>
					</CardHeader>
					<CardContent>
						<div class="space-y-3 text-sm">
							<div class="flex justify-between">
								<span class="text-muted-foreground">Connection</span>
								<span class="font-medium">
									{job.destination_connection?.name ?? 'N/A'}
									{#if job.destination_connection?.type}
										<span class="ml-2 rounded bg-white/10 px-1.5 py-0.5 text-[10px] font-bold uppercase text-[#8b79f7]">{job.destination_connection.type}</span>
									{/if}
									{#if job.destination_connection?.database_name}
										<span class="text-muted-foreground ml-1 text-xs font-normal">({job.destination_connection.database_name})</span>
									{/if}
								</span>
							</div>
							<div class="flex justify-between">
								<span class="text-muted-foreground">Connection ID</span>
								<span class="font-mono text-xs">{job.destination_connection?.id ?? job.target_connection_id}</span>
							</div>
							<div class="flex justify-between">
								<span class="text-muted-foreground">Table</span>
								<span class="font-medium">{job.destination_table ?? 'N/A'}</span>
							</div>
						</div>
					</CardContent>
				</Card>
				<Card>
					<CardHeader>
						<CardTitle class="text-sm font-medium">Sync Configuration</CardTitle>
					</CardHeader>
					<CardContent>
						<div class="space-y-3 text-sm">
							<div class="flex justify-between">
								<span class="text-muted-foreground">Sync Mode</span>
								<span class="font-medium capitalize">{job.sync_mode ?? 'N/A'}</span>
							</div>
						</div>
					</CardContent>
				</Card>
				<Card>
					<CardHeader>
						<CardTitle class="text-sm font-medium">Schedule</CardTitle>
					</CardHeader>
					<CardContent>
						<div class="space-y-3 text-sm">
							<div class="flex justify-between">
								<span class="text-muted-foreground">Type</span>
								<span class="font-medium capitalize">{job.schedule_type || '-'}</span>
							</div>
							<div class="flex justify-between items-center">
								<span class="text-muted-foreground">Config</span>
								<span class="font-medium">
									{#if job.schedule_type === 'interval'}
										{@const sc = typeof job.schedule_config === 'string' ? JSON.parse(job.schedule_config) : job.schedule_config}
										{sc?.value ?? '-'} {sc?.unit ?? '-'}
									{:else if job.schedule_type === 'cron'}
										{@const sc = typeof job.schedule_config === 'string' ? JSON.parse(job.schedule_config) : job.schedule_config}
										{sc?.expression ?? '-'}
									{:else if job.schedule_type === 'one-time'}
										{@const sc = typeof job.schedule_config === 'string' ? JSON.parse(job.schedule_config) : job.schedule_config}
										{sc?.date ?? '-'} {sc?.time ?? '-'}
									{:else}
										-
									{/if}
								</span>
							</div>
						</div>
					</CardContent>
				</Card>
				<Card>
					<CardHeader>
						<CardTitle class="text-sm font-medium">Retry</CardTitle>
					</CardHeader>
					<CardContent>
						<div class="space-y-3 text-sm">
							<div class="flex justify-between">
								<span class="text-muted-foreground">Retry Count</span>
								<span class="font-medium">{job.retry_count ?? 0}</span>
							</div>
							<div class="flex justify-between">
								<span class="text-muted-foreground">Retry Delay</span>
								<span class="font-medium">{job.retry_delay ?? 0}s</span>
							</div>
						</div>
					</CardContent>
				</Card>
				<Card>
					<CardHeader class="flex flex-row items-center justify-between pb-2">
						<CardTitle class="text-sm font-medium">Notifications</CardTitle>
						<Button variant="ghost" size="icon" class="h-6 w-6" onclick={openNotifModal}>
							<Pencil class="size-3" />
						</Button>
					</CardHeader>
					<CardContent>
						<div class="space-y-3 text-sm">
							<div class="flex justify-between">
								<span class="text-muted-foreground">On Success</span>
								<span class="font-medium">
									{#if job.notify_on_success}
										<CheckCircle2 class="size-4 text-emerald-500" />
									{:else}
										<XCircle class="size-4 text-muted-foreground" />
									{/if}
								</span>
							</div>
							<div class="flex justify-between">
								<span class="text-muted-foreground">On Failed</span>
								<span class="font-medium">
									{#if job.notify_on_failed}
										<CheckCircle2 class="size-4 text-red-500" />
									{:else}
										<XCircle class="size-4 text-muted-foreground" />
									{/if}
								</span>
							</div>
							<div class="flex justify-between">
								<span class="text-muted-foreground">Channels</span>
								<span class="font-medium capitalize">
									{job.notification_channels ? job.notification_channels.split(',').join(', ') : 'None'}
								</span>
							</div>
						</div>
					</CardContent>
				</Card>
				<Card>
					<CardHeader>
						<CardTitle class="text-sm font-medium">Metadata</CardTitle>
					</CardHeader>
					<CardContent>
						<div class="space-y-3 text-sm">
							<div class="flex justify-between">
								<span class="text-muted-foreground">Created By</span>
								<span class="font-medium">{job.creator?.full_name ?? job.created_by ?? '-'}</span>
							</div>
							<div class="flex justify-between">
								<span class="text-muted-foreground">Created At</span>
								<span class="font-medium">{formatFullDate(job.created_at)}</span>
							</div>
							<div class="flex justify-between">
								<span class="text-muted-foreground">Updated At</span>
								<span class="font-medium">{formatFullDate(job.updated_at)}</span>
							</div>
						</div>
					</CardContent>
				</Card>
				<Card class="lg:col-span-2">
					<CardHeader>
						<CardTitle class="text-sm font-medium">Field Mapping</CardTitle>
					</CardHeader>
					<CardContent class="p-0">
						{#if parsedFieldMapping}
							<div class="space-y-6 p-4">
								{#each Object.entries(parsedFieldMapping) as [tableName, fields]}
									<div class="space-y-3">
										<div class="flex items-center gap-2 px-2">
											<Database class="size-4 text-[#8b79f7]" />
											<h4 class="text-sm font-bold text-white">{tableName}</h4>
										</div>
										<div class="rounded-lg border bg-card text-card-foreground shadow-sm overflow-hidden">
											<Table>
												<TableHeader>
													<TableRow>
														<TableHead class="pl-6">Source Field</TableHead>
														<TableHead>Type</TableHead>
														<TableHead class="text-center">Map</TableHead>
														<TableHead>Target Field</TableHead>
														<TableHead>Type</TableHead>
														<TableHead class="text-right pr-6">Included</TableHead>
													</TableRow>
												</TableHeader>
												<TableBody>
													{#if Array.isArray(fields)}
														{#each fields as field}
															<TableRow>
																<TableCell class="font-medium pl-6">{field.sourceField}</TableCell>
																<TableCell class="text-muted-foreground text-xs">{field.sourceType}</TableCell>
																<TableCell class="text-center text-muted-foreground"><ArrowRight class="inline size-3" /></TableCell>
																<TableCell class="font-medium">{field.targetField}</TableCell>
																<TableCell class="text-muted-foreground text-xs">{field.targetType}</TableCell>
																<TableCell class="text-right pr-6">
																	{#if field.included}
																		<CheckCircle2 class="inline size-4 text-emerald-500" />
																	{:else}
																		<XCircle class="inline size-4 text-muted-foreground" />
																	{/if}
																</TableCell>
															</TableRow>
														{/each}
													{:else}
														<TableRow>
															<TableCell colspan={6} class="text-center text-muted-foreground italic py-4">Invalid mapping format</TableCell>
														</TableRow>
													{/if}
												</TableBody>
											</Table>
										</div>
									</div>
								{/each}
							</div>
						{:else}
							<div class="p-6">
								<pre class="max-w-full overflow-auto text-xs whitespace-pre-wrap">{formatJSON(job.field_mapping)}</pre>
							</div>
						{/if}
					</CardContent>
				</Card>

			</div>
		{/if}
	</div>

	<!-- Schedule Edit Modal -->
	<Dialog bind:open={isScheduleModalOpen}>
		<DialogContent class="sm:max-w-[500px]">
			<DialogHeader>
				<DialogTitle>Edit Schedule</DialogTitle>
				<DialogDescription>Change how often this job should run.</DialogDescription>
			</DialogHeader>
			<div class="space-y-6 py-4">
				<div class="grid grid-cols-3 gap-2">
					<button
						type="button"
						class="flex flex-col items-center gap-2 rounded-lg border p-3 transition-all hover:bg-white/5 aria-checked:border-primary aria-checked:bg-primary/5"
						role="radio"
						aria-checked={editingSchedule.type === 'interval'}
						onclick={() => (editingSchedule.type = 'interval')}
					>
						<Clock class="size-5 text-muted-foreground" />
						<span class="text-sm font-medium">Interval</span>
					</button>
					<button
						type="button"
						class="flex flex-col items-center gap-2 rounded-lg border p-3 transition-all hover:bg-white/5 aria-checked:border-primary aria-checked:bg-primary/5"
						role="radio"
						aria-checked={editingSchedule.type === 'cron'}
						onclick={() => (editingSchedule.type = 'cron')}
					>
						<CalendarIcon class="size-5 text-muted-foreground" />
						<span class="text-sm font-medium">Cron</span>
					</button>
					<button
						type="button"
						class="flex flex-col items-center gap-2 rounded-lg border p-3 transition-all hover:bg-white/5 aria-checked:border-primary aria-checked:bg-primary/5"
						role="radio"
						aria-checked={editingSchedule.type === 'one-time'}
						onclick={() => (editingSchedule.type = 'one-time')}
					>
						<ArrowRight class="size-5 text-muted-foreground" />
						<span class="text-sm font-medium">One-time</span>
					</button>
				</div>

				{#if editingSchedule.type === 'interval'}
					<div class="flex items-end gap-4">
						<div class="flex-1 space-y-2">
							<Label for="edit-interval-value">Every</Label>
							<Input id="edit-interval-value" type="number" min="1" bind:value={editingSchedule.intervalValue as any} />
						</div>
						<div class="flex-1 space-y-2">
							<Label for="edit-interval-unit">Unit</Label>
							<Select type="single" value={editingSchedule.intervalUnit} onValueChange={(v) => editingSchedule.intervalUnit = v as string}>
								<SelectTrigger class="w-full" id="edit-interval-unit">
									<SelectValue />
								</SelectTrigger>
								<SelectContent class="p-2">
									<SelectItem value="minutes">Minutes</SelectItem>
									<SelectItem value="hours">Hours</SelectItem>
									<SelectItem value="days">Days</SelectItem>
								</SelectContent>
							</Select>
						</div>
					</div>
				{/if}

				{#if editingSchedule.type === 'cron'}
					<div class="space-y-4">
						<div class="space-y-2">
							<Label for="edit-cron-expr">Cron Expression</Label>
							<Input id="edit-cron-expr" placeholder="0 * * * *" bind:value={editingSchedule.cronExpression} />
						</div>
						<div class="flex flex-wrap gap-2">
							{#each CRON_PRESETS as preset}
								<Button variant="outline" size="sm" onclick={() => (editingSchedule.cronExpression = preset.expr)}>{preset.label}</Button>
							{/each}
						</div>
						{#if editingSchedule.cronExpression.trim()}
							<div class="rounded-lg border bg-muted/30 px-3 py-2 text-sm">
								<p><span class="font-medium">Description:</span> {getCronDescription(editingSchedule.cronExpression)}</p>
							</div>
						{/if}
					</div>
				{/if}

				{#if editingSchedule.type === 'one-time'}
					<div class="grid grid-cols-2 gap-3">
						<div class="space-y-2">
							<Label for="edit-one-date">Date</Label>
							<div class="relative">
								<Input id="edit-one-date" type="date" bind:value={editingSchedule.oneTimeDate} />
								<CalendarIcon class="pointer-events-none absolute top-1/2 right-2.5 size-4 -translate-y-1/2 text-muted-foreground" />
							</div>
						</div>
						<div class="space-y-2">
							<Label for="edit-one-time">Time</Label>
							<div class="relative">
								<Input id="edit-one-time" type="time" bind:value={editingSchedule.oneTimeTime} />
								<Clock class="pointer-events-none absolute top-1/2 right-2.5 size-4 -translate-y-1/2 text-muted-foreground" />
							</div>
						</div>
					</div>
					<div class="space-y-2">
						<Label for="edit-tz">Timezone</Label>
						<div class="relative">
							<Select type="single" value={editingSchedule.timezone} onValueChange={(v) => (editingSchedule.timezone = v as string)}>
								<SelectTrigger class="w-full" id="edit-tz">
									<SelectValue />
								</SelectTrigger>
								<SelectContent class="p-2">
									{#each TIMEZONES as tz}
										<SelectItem value={tz}>{tz}</SelectItem>
									{/each}
								</SelectContent>
							</Select>
							<Globe class="pointer-events-none absolute top-1/2 right-8 size-4 -translate-y-1/2 text-muted-foreground" />
						</div>
					</div>
				{/if}
			</div>
			<DialogFooter>
				<Button variant="ghost" onclick={() => (isScheduleModalOpen = false)} disabled={savingSchedule}>Cancel</Button>
				<Button onclick={saveSchedule} disabled={savingSchedule}>
					{#if savingSchedule}
						<Loader2 class="size-4 animate-spin mr-2" />
					{/if}
					Save Schedule
				</Button>
			</DialogFooter>
		</DialogContent>
	</Dialog>

	<!-- Execution Detail Modal -->
	<Dialog bind:open={showExecModal}>
		<DialogContent class="sm:max-w-lg">
			<DialogHeader>
				<DialogTitle>Execution Detail</DialogTitle>
				<DialogDescription>ID: {selectedExec?.id}</DialogDescription>
			</DialogHeader>
			{#if selectedExec}
				<div class="space-y-3 text-sm">
					<div class="flex justify-between">
						<span class="text-muted-foreground">Status</span>
						<Badge variant={statusVariant(selectedExec.status)} class="capitalize"
							>{selectedExec.status}</Badge
						>
					</div>
					<div class="flex justify-between">
						<span class="text-muted-foreground">Job</span>
						<span class="font-medium">{selectedExec.job_name}</span>
					</div>
					<div class="flex justify-between">
						<span class="text-muted-foreground">Started At</span>
						<span>{formatFullDate(selectedExec.started_at)}</span>
					</div>
					<div class="flex justify-between">
						<span class="text-muted-foreground">Finished At</span>
						<span>{formatFullDate(selectedExec.finished_at)}</span>
					</div>
					<div class="flex justify-between">
						<span class="text-muted-foreground">Duration</span>
						<span>{formatDuration(selectedExec.started_at, selectedExec.finished_at, selectedExec.status)}</span>
					</div>
					<div class="flex justify-between">
						<span class="text-muted-foreground">Rows Processed</span>
						<span>{selectedExec.rows_processed ?? '-'}</span>
					</div>
					{#if selectedExec.error_message}
						<div class="border-t pt-2">
							<p class="text-muted-foreground mb-1 text-xs font-medium">Error Message</p>
							<pre
								class="text-destructive bg-destructive/5 border-destructive/20 rounded-lg border p-3 text-xs whitespace-pre-wrap">{selectedExec.error_message}</pre>
						</div>
					{/if}
					{#if selectedExec.logs}
						<div class="border-t pt-2">
							<p class="text-muted-foreground mb-1 text-xs font-medium">Execution Logs</p>
							<pre
								class="bg-muted text-foreground rounded-lg border p-3 text-[10px] font-mono whitespace-pre-wrap max-h-60 overflow-y-auto">{selectedExec.logs}</pre>
						</div>
					{/if}
				</div>
			{/if}
			<DialogFooter>
				<Button variant="ghost" onclick={() => (showExecModal = false)}>Close</Button>
			</DialogFooter>
		</DialogContent>
	</Dialog>

	<!-- Notifications Edit Modal -->
	<Dialog bind:open={isNotifModalOpen}>
		<DialogContent class="sm:max-w-[425px]">
			<DialogHeader>
				<DialogTitle>Edit Notifications</DialogTitle>
				<DialogDescription>Configure alerts for this sync job.</DialogDescription>
			</DialogHeader>
			<div class="space-y-6 py-4">
				<div class="space-y-4">
					<div class="flex items-center justify-between">
						<div class="space-y-0.5">
							<Label>Notify on Success</Label>
							<p class="text-xs text-muted-foreground">Send a message when sync completes successfully</p>
						</div>
						<input type="checkbox" bind:checked={editingNotif.success} class="h-4 w-4 rounded border-white/10 bg-[#15131d] text-[#8b79f7]" />
					</div>
					<div class="flex items-center justify-between">
						<div class="space-y-0.5">
							<Label>Notify on Error</Label>
							<p class="text-xs text-muted-foreground">Send a message when sync fails</p>
						</div>
						<input type="checkbox" bind:checked={editingNotif.failed} class="h-4 w-4 rounded border-white/10 bg-[#15131d] text-[#8b79f7]" />
					</div>
				</div>
				<div class="space-y-3">
					<Label>Notification Channels</Label>
					<div class="flex flex-col gap-2">
						<label class="flex items-center gap-3 rounded-lg border border-white/10 p-3 hover:bg-white/5 cursor-pointer">
							<input type="checkbox" value="discord" bind:group={editingNotif.channels} class="h-4 w-4 rounded border-white/10 text-[#5865F2]" />
							<MessageCircle class="size-4 text-[#5865F2]" />
							<span class="text-sm font-medium text-white">Discord</span>
						</label>
						<label class="flex items-center gap-3 rounded-lg border border-white/10 p-3 hover:bg-white/5 cursor-pointer">
							<input type="checkbox" value="telegram" bind:group={editingNotif.channels} class="h-4 w-4 rounded border-white/10 text-[#0088cc]" />
							<Bell class="size-4 text-[#0088cc]" />
							<span class="text-sm font-medium text-white">Telegram</span>
						</label>
					</div>
				</div>
			</div>
			<DialogFooter>
				<Button variant="outline" onclick={() => (isNotifModalOpen = false)}>Cancel</Button>
				<Button onclick={saveNotifications} disabled={savingNotif}>
					{#if savingNotif}
						<Loader2 class="mr-2 h-4 w-4 animate-spin" />
					{/if}
					Save Changes
				</Button>
			</DialogFooter>
		</DialogContent>
	</Dialog>

	<!-- Delete Confirmation Dialog -->
	<Dialog bind:open={showDeleteDialog}>
		<DialogContent class="sm:max-w-md">
			<DialogHeader>
				<DialogTitle>Delete Job</DialogTitle>
				<DialogDescription>
					Are you sure you want to delete "{job.name}"? This action cannot be undone.
				</DialogDescription>
			</DialogHeader>
			<DialogFooter>
				<Button
					variant="ghost"
					onclick={() => {
						showDeleteDialog = false;
					}}
				>
					Cancel
				</Button>
				<Button variant="destructive" onclick={handleDelete} disabled={deleting}>
					{deleting ? 'Deleting...' : 'Delete'}
				</Button>
			</DialogFooter>
		</DialogContent>
	</Dialog>


{/if}

<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/stores';
	import { onMount } from 'svelte';
	import { apiGet } from '$lib/api';
	import { createWizardStore, getCronDescription, CRON_PRESETS } from '$lib/stores/wizard.svelte';
	import StepIndicator from '$lib/components/wizard/step-indicator.svelte';
	import { Button } from '$lib/components/ui/button';
	import { Input } from '$lib/components/ui/input';
	import { Label } from '$lib/components/ui/label';
	import {
		Select,
		SelectTrigger,
		SelectContent,
		SelectItem,
		SelectValue
	} from '$lib/components/ui/select';
	import {
		Table,
		TableBody,
		TableCell,
		TableHead,
		TableHeader,
		TableRow
	} from '$lib/components/ui/table';
	import ChevronLeft from '@lucide/svelte/icons/chevron-left';
	import ChevronRight from '@lucide/svelte/icons/chevron-right';
	import Plus from '@lucide/svelte/icons/plus';
	import Loader from '@lucide/svelte/icons/loader';
	import Calendar from '@lucide/svelte/icons/calendar';
	import Clock from '@lucide/svelte/icons/clock';
	import Globe from '@lucide/svelte/icons/globe';
	import AlertCircle from '@lucide/svelte/icons/alert-circle';
	import Link2 from '@lucide/svelte/icons/link-2';
	import Unlink from '@lucide/svelte/icons/unlink';
	import Table2 from '@lucide/svelte/icons/table-2';
	import Columns3 from '@lucide/svelte/icons/columns-3';
	import Trash2 from '@lucide/svelte/icons/trash-2';
	import ArrowRight from '@lucide/svelte/icons/arrow-right';
	import Check from '@lucide/svelte/icons/check';
	import X from '@lucide/svelte/icons/x';
	import Database from '@lucide/svelte/icons/database';
	import MessageCircle from '@lucide/svelte/icons/message-circle';
	import Bell from '@lucide/svelte/icons/bell';
	import Search from '@lucide/svelte/icons/search';

	const wiz = createWizardStore();
	const jobId = $page.params.id;

	let schedulePreviewDesc = $state<string>('');
	let scheduleNextRuns = $state<string[]>([]);
	let previewLoading = $state<boolean>(false);
	let destTableMode = $state<'select' | 'new'>('select');
	let newDestTableName = $state<string>('');
	let showDestCreate = $state<boolean>(false);
	let searchSourceTable = $state('');
	let searchDestTable = $state('');
	
	let pageLoading = $state<boolean>(true);
	let loadError = $state<string>('');
	let nameErr = $state<string>('');

	onMount(async () => {
		wiz.fetchConnections();
		try {
			const job = await apiGet<any>(`/jobs/${jobId}`);
			wiz.data.name = job.name;
			wiz.data.description = job.description ?? '';
			wiz.data.syncMode = job.sync_mode ?? job.syncMode ?? 'full';
			wiz.data.sourceConnectionId = job.source_connection_id;
			wiz.data.sourceTable = job.source_table;
			wiz.data.destConnectionId = job.destination_connection_id;
			wiz.data.destTable = job.destination_table;
			
			wiz.data.notifyOnSuccess = job.notify_on_success || false;
			wiz.data.notifyOnFailed = job.notify_on_failed || false;
			wiz.data.notificationChannels = (job.notification_channels || '').split(',').filter(Boolean);
			
			if (job.field_mapping) {
				try {
					const fmParsed = typeof job.field_mapping === 'string' ? JSON.parse(job.field_mapping) : job.field_mapping;
					const sourceTables = job.source_table ? job.source_table.split(',') : [];
					const destTables = job.destination_table ? job.destination_table.split(',') : [];

					if (sourceTables.length === 1) {
						wiz.tableMappings = [{
							sourceTable: sourceTables[0],
							destTable: destTables[0] || '',
							destTableNewName: '',
							fieldMappings: Array.isArray(fmParsed) ? fmParsed : (fmParsed[sourceTables[0]] || [])
						}];
					} else if (sourceTables.length > 1) {
						wiz.tableMappings = sourceTables.map((st: string, i: number) => ({
							sourceTable: st,
							destTable: destTables[i] || '',
							destTableNewName: '',
							fieldMappings: fmParsed[st] || []
						}));
					} else {
						wiz.tableMappings = [];
					}
				} catch {
					wiz.tableMappings = [];
				}
			} else if (job.source_table === '*' && job.destination_table === '*') {
				wiz.tableMappings = [{ sourceTable: '*', destTable: '*', destTableNewName: '', fieldMappings: [] }];
			} else {
				wiz.tableMappings = [];
			}

			wiz.fetchSourceTables();
			wiz.fetchDestTables();
			
			if (job.schedule_type) {
				wiz.data.schedule.type = job.schedule_type;
				if (typeof job.schedule_config === 'string') {
					try {
						const sc = JSON.parse(job.schedule_config);
						if (job.schedule_type === 'interval') {
							wiz.data.schedule.intervalValue = sc.value || 30;
							wiz.data.schedule.intervalUnit = sc.unit || 'minutes';
						} else if (job.schedule_type === 'cron') {
							wiz.data.schedule.cronExpression = sc.expression || '';
						} else if (job.schedule_type === 'one_time' && sc.run_at) {
							const d = new Date(sc.run_at);
							wiz.data.schedule.oneTimeDate = d.toISOString().split('T')[0];
							wiz.data.schedule.oneTimeTime = d.toTimeString().split(' ')[0].substring(0, 5);
						}
					} catch {}
				} else if (job.schedule_config) {
					if (job.schedule_type === 'interval') {
						wiz.data.schedule.intervalValue = job.schedule_config.value || 30;
						wiz.data.schedule.intervalUnit = job.schedule_config.unit || 'minutes';
					} else if (job.schedule_type === 'cron') {
						wiz.data.schedule.cronExpression = job.schedule_config.expression || '';
					} else if (job.schedule_type === 'one_time' && job.schedule_config.run_at) {
						const d = new Date(job.schedule_config.run_at);
						wiz.data.schedule.oneTimeDate = d.toISOString().split('T')[0];
						wiz.data.schedule.oneTimeTime = d.toTimeString().split(' ')[0].substring(0, 5);
					}
				}
			}
		} catch (e: any) {
			loadError = e.message || 'Failed to load job details';
		} finally {
			pageLoading = false;
			const stepParam = $page.url.searchParams.get('step');
			if (stepParam) {
				const stepNum = parseInt(stepParam);
				if (!isNaN(stepNum) && stepNum >= 1 && stepNum <= 5) {
					wiz.currentStep = stepNum;
				}
			}
		}
	});

	$effect(() => {
		if (wiz.currentStep === 3 && wiz.tableMappings.length > 0 && wiz.selectedMappingIdx === -1) {
			wiz.setSelectedMapping(0);
		}
	});

	function validateStep1(): boolean {
		nameErr = '';
		if (!wiz.data.name.trim()) {
			nameErr = 'Job name is required';
			return false;
		}
		return true;
	}

	function validateStep2(): boolean {
		if (!wiz.data.sourceConnectionId || !wiz.data.destConnectionId) return false;
		if (wiz.tableMappings.length === 0) return false;
		return wiz.tableMappings.every(m => m.destTable || m.destTableNewName);
	}

	function goNext() {
		switch (wiz.currentStep) {
			case 1:
				if (!validateStep1()) return;
				break;
			case 2:
				if (!validateStep2()) return;
				break;
		}
		if (wiz.currentStep < 5) {
			wiz.currentStep++;
		}
	}

	function goBack() {
		if (wiz.currentStep > 1) wiz.currentStep--;
	}

	function handleStepClick(step: number) {
		if (step < wiz.currentStep) {
			wiz.currentStep = step;
		}
	}

	function handleSubmit(activate: boolean) {
		wiz.save(activate, jobId).then((res) => {
			if (res.id) goto(`/jobs/${res.id}`);
		});
	}

	function onSourceConnectionChange(connId: string) {
		wiz.data.sourceConnectionId = connId;
		wiz.fetchSourceTables();
	}

	function onDestConnectionChange(connId: string) {
		wiz.data.destConnectionId = connId;
		wiz.fetchDestTables();
	}

	function doAddMapping(srcTable: string) {
		if (destTableMode === 'new' && newDestTableName.trim()) {
			wiz.addNewDestMapping(srcTable, newDestTableName.trim());
			destTableMode = 'select';
			newDestTableName = '';
		} else if (wiz.selectedDestTable) {
			wiz.addMapping(srcTable, wiz.selectedDestTable);
		}
		wiz.selectedSourceTable = null;
		wiz.selectedDestTable = null;
		wiz.setSelectedMapping(wiz.tableMappings.length - 1);
	}

	function loadPreview() {
		if (wiz.data.schedule.type !== 'cron') return;
		previewLoading = true;
		wiz.schedulePreview().then((res) => {
			if (res) {
				schedulePreviewDesc = res.description;
				scheduleNextRuns = res.nextRuns;
			}
			previewLoading = false;
		});
	}
</script>

<div class="mx-auto max-w-5xl px-4 py-8 sm:px-6 lg:px-8">
	<div class="mb-8 flex items-center justify-between">
		<h1 class="text-2xl font-bold tracking-tight text-white">Edit Job</h1>
		<button
			class="flex items-center gap-1.5 rounded-full bg-white/5 px-4 py-2 text-sm font-medium text-white transition-colors hover:bg-white/10"
			onclick={() => goto(`/jobs/${jobId}`)}>Cancel</button
		>
	</div>

	{#if pageLoading}
		<div class="flex items-center justify-center py-16">
			<Loader class="size-6 animate-spin text-muted-foreground" />
		</div>
	{:else if loadError}
		<div class="flex items-center gap-2 rounded-lg border border-destructive/30 bg-destructive/5 px-4 py-3 text-sm text-destructive">
			<AlertCircle class="size-4 shrink-0" />
			{loadError}
		</div>
	{:else}

	<div class="mb-8">
		<StepIndicator steps={wiz.stepLabels} current={wiz.currentStep} onStepClick={handleStepClick} />
	</div>

	<!-- Step 1: Job Info -->
	{#if wiz.currentStep === 1}
		<div class="rounded-[2rem] bg-[#1e1c2a] p-8 shadow-xl">
			<div class="mb-6">
				<h2 class="mb-1 text-xl font-bold text-white">Job Information</h2>
				<p class="text-sm text-gray-400">Basic details about your sync job</p>
			</div>
			<div class="space-y-6">
				<div class="space-y-2">
					<Label for="job-name">Job Name</Label>
					<Input
						id="job-name"
						bind:value={wiz.data.name}
						placeholder="My Sync Job"
						aria-invalid={!!nameErr}
					/>
					{#if nameErr}
						<p class="text-xs text-destructive">{nameErr}</p>
					{/if}
				</div>
				<div class="space-y-2">
					<Label for="job-desc">Description</Label>
					<textarea
						id="job-desc"
						bind:value={wiz.data.description}
						placeholder="Optional description"
						class="min-h-20 w-full min-w-0 rounded-lg border border-input bg-transparent px-2.5 py-1.5 text-base transition-colors outline-none file:text-foreground placeholder:text-muted-foreground focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 disabled:pointer-events-none disabled:cursor-not-allowed disabled:bg-input/50 disabled:opacity-50 aria-invalid:border-destructive aria-invalid:ring-3 aria-invalid:ring-destructive/20 md:text-sm dark:bg-input/30 dark:disabled:bg-input/80 dark:aria-invalid:border-destructive/50 dark:aria-invalid:ring-destructive/40"
					></textarea>
				</div>
				<div class="space-y-2">
					<Label>Sync Mode</Label>
					<div class="flex gap-3">
						<button
							type="button"
							onclick={() => (wiz.data.syncMode = 'full')}
							class="flex items-center gap-2 rounded-lg border px-4 py-2 text-sm transition-colors aria-checked:border-primary aria-checked:bg-primary/5"
							role="radio"
							aria-checked={wiz.data.syncMode === 'full'}
						>
							<span class="flex size-4 items-center justify-center rounded-full border">
								{#if wiz.data.syncMode === 'full'}
									<span class="size-2 rounded-full bg-primary"></span>
								{/if}
							</span>
							Full Sync
						</button>
						<button
							type="button"
							onclick={() => (wiz.data.syncMode = 'incremental')}
							class="flex items-center gap-2 rounded-lg border px-4 py-2 text-sm transition-colors aria-checked:border-primary aria-checked:bg-primary/5"
							role="radio"
							aria-checked={wiz.data.syncMode === 'incremental'}
						>
							<span class="flex size-4 items-center justify-center rounded-full border">
								{#if wiz.data.syncMode === 'incremental'}
									<span class="size-2 rounded-full bg-primary"></span>
								{/if}
							</span>
							Incremental
						</button>
					</div>
				</div>
			</div>
		</div>
	{/if}

	<!-- Step 2: Connections + Table Mapping -->
	{#if wiz.currentStep === 2}
		<div class="rounded-[2rem] bg-[#1e1c2a] p-8 shadow-xl">
			<div class="mb-6">
				<h2 class="mb-1 text-xl font-bold text-white">Connections & Table Mapping</h2>
				<p class="text-sm text-gray-400">Select source and destination, then map tables</p>
			</div>

			<div class="mb-8 grid grid-cols-2 gap-6">
				<!-- Source Connection -->
				<div class="space-y-2">
					<Label for="source-conn" class="flex items-center gap-2">
						<span class="size-2 rounded-full bg-green-500"></span>
						Source Connection
					</Label>
					{#if wiz.loadingSources}
						<div class="flex items-center gap-2 py-2 text-sm text-muted-foreground">
							<Loader class="size-4 animate-spin" />
							Loading...
						</div>
					{:else}
						<Select
							type="single"
							value={wiz.data.sourceConnectionId}
							onValueChange={(v) => onSourceConnectionChange(v as string)}
						>
							<SelectTrigger class="w-full" id="source-conn">
								<SelectValue placeholder="Select source...">
									{wiz.sourceConnections.find(c => String(c.id) === wiz.data.sourceConnectionId)?.name ?? 'Select source...'}
								</SelectValue>
							</SelectTrigger>
							<SelectContent class="p-2">
								{#each wiz.sourceConnections as conn}
									<SelectItem value={String(conn.id)}>{conn.name} ({conn.type})</SelectItem>
								{/each}
							</SelectContent>
						</Select>
					{/if}
				</div>

				<!-- Destination Connection -->
				<div class="space-y-2">
					<Label for="dest-conn" class="flex items-center gap-2">
						<span class="size-2 rounded-full bg-blue-500"></span>
						Destination Connection
					</Label>
					{#if wiz.loadingDests}
						<div class="flex items-center gap-2 py-2 text-sm text-muted-foreground">
							<Loader class="size-4 animate-spin" />
							Loading...
						</div>
					{:else}
						<Select
							type="single"
							value={wiz.data.destConnectionId}
							onValueChange={(v) => onDestConnectionChange(v as string)}
						>
							<SelectTrigger class="w-full" id="dest-conn">
								<SelectValue placeholder="Select destination...">
									{wiz.destConnections.find(c => String(c.id) === wiz.data.destConnectionId)?.name ?? 'Select destination...'}
								</SelectValue>
							</SelectTrigger>
							<SelectContent class="p-2">
								{#each wiz.destConnections as conn}
									<SelectItem value={String(conn.id)}>{conn.name} ({conn.type})</SelectItem>
								{/each}
							</SelectContent>
						</Select>
					{/if}
				</div>
			</div>

			{#if wiz.data.sourceConnectionId && wiz.data.destConnectionId}
				<div class="mb-6 flex items-center justify-between rounded-lg border border-primary/20 bg-primary/5 px-4 py-3">
					<div>
						<h3 class="text-sm font-semibold text-primary">Full Database Sync</h3>
						<p class="text-xs text-muted-foreground">Automatically sync all tables from source to destination without manual mapping.</p>
					</div>
					<Button variant="secondary" size="sm" onclick={() => {
						wiz.tableMappings = [{ sourceTable: '*', destTable: '*', destTableNewName: '', fieldMappings: [] }];
					}}>
						Sync All Tables (*)
					</Button>
				</div>

				<div class="grid grid-cols-[1fr_auto_1fr] gap-4">
					<!-- Source tables -->
					<div class="rounded-lg border border-white/10">
						<div class="flex items-center gap-2 border-b border-white/10 px-4 py-3">
							<Table2 class="size-4 text-green-400" />
							<span class="text-sm font-medium text-white">Source Tables</span>
						</div>
						<div class="p-2">
							<div class="mb-2 relative">
								<Search class="absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground" />
								<Input
									type="text"
									placeholder="Search source tables..."
									bind:value={searchSourceTable}
									class="h-8 pl-8 text-xs"
								/>
							</div>
							{#if wiz.loadingTables}
								<div class="flex items-center gap-2 py-4 text-sm text-muted-foreground">
									<Loader class="size-4 animate-spin" />
									Loading tables...
								</div>
							{:else if wiz.sourceTables.length === 0}
								<p class="py-4 text-center text-sm text-muted-foreground">No tables found</p>
							{:else}
								<div class="max-h-80 space-y-1 overflow-y-auto">
									{#each wiz.sourceTables.filter(t => t.toLowerCase().includes(searchSourceTable.toLowerCase())) as table}
										<button
											type="button"
											onclick={() => {
												wiz.selectSourceTable(table);
												wiz.selectedSourceTable = table;
												wiz.selectedDestTable = null;
											}}
											class="flex w-full items-center gap-2 rounded-lg px-3 py-2 text-left text-sm transition-colors hover:bg-white/5 aria-checked:bg-green-500/10 aria-checked:text-green-400"
											role="checkbox"
											aria-checked={wiz.selectedSourceTable === table}
										>
											<Table2 class="size-3.5 shrink-0 opacity-60" />
											<span class="truncate">{table}</span>
										</button>
									{/each}
								</div>
							{/if}
						</div>
					</div>

					<!-- Arrow / mapping controls -->
					<div class="flex flex-col items-center justify-center gap-3 py-4">
						{#if wiz.selectedSourceTable && wiz.selectedDestTable}
							<button
								type="button"
								onclick={() => doAddMapping(wiz.selectedSourceTable!)}
								class="flex size-10 items-center justify-center rounded-full bg-green-500/20 text-green-400 transition-colors hover:bg-green-500/30"
								title="Map tables"
							>
								<Plus class="size-5" />
							</button>
						{:else if wiz.selectedSourceTable && destTableMode === 'new' && newDestTableName.trim()}
							<button
								type="button"
								onclick={() => doAddMapping(wiz.selectedSourceTable!)}
								class="flex size-10 items-center justify-center rounded-full bg-green-500/20 text-green-400 transition-colors hover:bg-green-500/30"
								title="Create dest table and map"
							>
								<Plus class="size-5" />
							</button>
						{:else}
							<div class="flex size-10 items-center justify-center rounded-full bg-white/5 text-muted-foreground">
								<ArrowRight class="size-5" />
							</div>
						{/if}
					</div>

					<!-- Destination tables -->
					<div class="rounded-lg border border-white/10">
						<div class="flex items-center gap-2 border-b border-white/10 px-4 py-3">
							<Table2 class="size-4 text-blue-400" />
							<span class="text-sm font-medium text-white">Destination Tables</span>
							<div class="ml-auto">
								<button
									type="button"
									onclick={() => {
										showDestCreate = !showDestCreate;
										if (showDestCreate) destTableMode = 'new';
										else destTableMode = 'select';
									}}
									class="flex items-center gap-1 rounded-md px-2 py-1 text-xs text-blue-400 transition-colors hover:bg-blue-500/10"
								>
									<Plus class="size-3" />
									New
								</button>
							</div>
						</div>
						<div class="p-2">
							{#if showDestCreate}
								<div class="mb-3 rounded-lg border border-blue-500/20 bg-blue-500/5 p-3">
									<Label class="text-xs">New table name</Label>
									<div class="mt-1 flex gap-2">
										<Input
											bind:value={newDestTableName}
											placeholder="Enter table name"
										/>
									</div>
								</div>
							{/if}

							<div class="mb-2 relative mt-2">
								<Search class="absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground" />
								<Input
									type="text"
									placeholder="Search destination tables..."
									bind:value={searchDestTable}
									class="h-8 pl-8 text-xs"
								/>
							</div>

							{#if wiz.loadingTables}
								<div class="flex items-center gap-2 py-4 text-sm text-muted-foreground">
									<Loader class="size-4 animate-spin" />
									Loading tables...
								</div>
							{:else if wiz.destTables.length === 0}
								<p class="py-4 text-center text-sm text-muted-foreground">No tables found</p>
							{:else}
								<div class="max-h-80 space-y-1 overflow-y-auto">
									{#each wiz.destTables.filter(t => t.toLowerCase().includes(searchDestTable.toLowerCase())) as table}
										<button
											type="button"
											onclick={() => {
												wiz.selectDestTable(table);
												wiz.selectedDestTable = table;
												destTableMode = 'select';
												showDestCreate = false;
											}}
											class="flex w-full items-center gap-2 rounded-lg px-3 py-2 text-left text-sm transition-colors hover:bg-white/5 aria-checked:bg-blue-500/10 aria-checked:text-blue-400"
											role="checkbox"
											aria-checked={wiz.selectedDestTable === table}
										>
											<Table2 class="size-3.5 shrink-0 opacity-60" />
											<span class="truncate">{table}</span>
										</button>
									{/each}
								</div>
							{/if}
						</div>
					</div>
				</div>

				<!-- Existing mappings list -->
				{#if wiz.tableMappings.length > 0}
					<div class="mt-6">
						<div class="mb-3 flex items-center gap-2">
							<Link2 class="size-4 text-primary" />
							<span class="text-sm font-medium text-white">Table Mappings ({wiz.tableMappings.length})</span>
						</div>
						<div class="space-y-2">
							{#each wiz.tableMappings as mapping, idx}
								<div
									class="flex items-center gap-3 rounded-lg border px-4 py-3 transition-colors {wiz.selectedMappingIdx === idx ? 'border-primary/50 bg-primary/5' : 'border-white/10 hover:bg-white/5'}"
								>
									<div class="min-w-0 flex-1">
										<div class="flex items-center gap-2 text-sm">
											<span class="font-medium text-green-400">{mapping.sourceTable}</span>
											<ArrowRight class="size-3.5 text-muted-foreground" />
											<span class="font-medium text-blue-400">{mapping.destTable || mapping.destTableNewName}</span>
											{#if !mapping.destTable && mapping.destTableNewName}
												<span class="rounded bg-blue-500/10 px-1.5 py-0.5 text-[10px] text-blue-400">new</span>
											{/if}
										</div>
										<p class="text-xs text-muted-foreground">{mapping.fieldMappings.length > 0 ? `${mapping.fieldMappings.filter(f => f.included).length}/${mapping.fieldMappings.length} columns mapped` : 'No columns mapped yet'}</p>
									</div>
									<div class="flex items-center gap-1">
										<button
											type="button"
											onclick={() => wiz.setSelectedMapping(idx)}
											class="rounded-md p-1.5 text-muted-foreground transition-colors hover:bg-white/10 hover:text-white"
											title="Configure columns"
										>
											<Columns3 class="size-4" />
										</button>
										<button
											type="button"
											onclick={() => wiz.removeMapping(mapping.sourceTable)}
											class="rounded-md p-1.5 text-muted-foreground transition-colors hover:bg-red-500/10 hover:text-red-400"
											title="Remove mapping"
										>
											<Trash2 class="size-4" />
										</button>
									</div>
								</div>
							{/each}
						</div>
					</div>
				{/if}
			{:else}
				<div class="flex flex-col items-center gap-3 py-12 text-center">
					<Link2 class="size-12 text-muted-foreground opacity-30" />
					<p class="text-sm text-muted-foreground">Select both source and destination connections to begin mapping tables</p>
				</div>
			{/if}
		</div>
	{/if}

	<!-- Step 3: Column Mapping -->
	{#if wiz.currentStep === 3}
		<div class="rounded-[2rem] bg-[#1e1c2a] p-8 shadow-xl">
			<div class="mb-6">
				<h2 class="mb-1 text-xl font-bold text-white">Column Mapping</h2>
				<p class="text-sm text-gray-400">Map columns between source and destination tables</p>
			</div>

			{#if wiz.tableMappings.length === 0}
				<div class="flex flex-col items-center gap-3 py-12 text-center">
					<Columns3 class="size-12 text-muted-foreground opacity-30" />
					<p class="text-sm text-muted-foreground">No table mappings found. Go back to Step 2 to map tables.</p>
				</div>
			{:else}
				<!-- Table mapping selector tabs -->
				<div class="mb-6 flex flex-wrap gap-2">
					{#each wiz.tableMappings as mapping, idx}
						<button
							type="button"
							onclick={() => wiz.setSelectedMapping(idx)}
							class="rounded-lg border px-3 py-2 text-xs font-medium transition-colors {wiz.selectedMappingIdx === idx ? 'border-primary bg-primary/10 text-primary' : 'border-white/10 text-muted-foreground hover:bg-white/5'}"
						>
							{mapping.sourceTable}
							<span class="mx-1 opacity-50">&rarr;</span>
							{mapping.destTable || mapping.destTableNewName}
						</button>
					{/each}
				</div>

				{#if wiz.selectedMappingIdx >= 0 && wiz.selectedMappingIdx < wiz.tableMappings.length}
					{@const mapping = wiz.tableMappings[wiz.selectedMappingIdx]}

					{#if mapping.sourceTable === '*'}
						<div class="flex flex-col items-center gap-3 py-12 text-center border rounded-lg bg-muted/5">
							<Database class="size-12 text-muted-foreground opacity-30" />
							<p class="text-sm font-medium">Full Database Sync</p>
							<p class="text-xs text-muted-foreground">All tables and their columns will be automatically synced. No manual column mapping is required.</p>
						</div>
					{:else}
					<div class="mb-4 grid grid-cols-2 gap-6">
						<!-- Source columns (auto-fetched) -->
						<div class="rounded-lg border border-white/10">
							<div class="border-b border-white/10 px-4 py-2.5">
								<p class="text-xs font-medium text-green-400">Source: {mapping.sourceTable}</p>
							</div>
							<div class="p-2">
								{#if wiz.loadingSourceColumns}
									<div class="flex items-center gap-2 py-4 text-sm text-muted-foreground">
										<Loader class="size-4 animate-spin" />
										Loading columns...
									</div>
								{:else if wiz.sourceColumns.length === 0}
									<button
										type="button"
										onclick={() => wiz.fetchSourceColumns(mapping.sourceTable)}
										class="w-full py-4 text-sm text-primary hover:underline"
									>
										Load columns for {mapping.sourceTable}
									</button>
								{:else}
									<div class="space-y-1">
										{#each wiz.sourceColumns as col}
											<div class="flex items-center gap-2 rounded-lg px-3 py-1.5 text-sm">
												<span class="font-medium text-white">{col.name}</span>
												<span class="rounded bg-green-500/10 px-1.5 py-0.5 text-[10px] text-green-400">{col.type}</span>
											</div>
										{/each}
									</div>
								{/if}
							</div>
						</div>

						<!-- Destination columns (auto-fetched) -->
						<div class="rounded-lg border border-white/10">
							<div class="border-b border-white/10 px-4 py-2.5">
								<p class="text-xs font-medium text-blue-400">Destination: {mapping.destTable || mapping.destTableNewName}</p>
							</div>
							<div class="p-2">
								{#if mapping.destTable && (wiz.loadingDestColumns)}
									<div class="flex items-center gap-2 py-4 text-sm text-muted-foreground">
										<Loader class="size-4 animate-spin" />
										Loading columns...
									</div>
								{:else if mapping.destTable && wiz.destColumns.length === 0}
									<button
										type="button"
										onclick={() => wiz.fetchDestColumns(mapping.destTable!)}
										class="w-full py-4 text-sm text-primary hover:underline"
									>
										Load columns for {mapping.destTable}
									</button>
								{:else if !mapping.destTable && mapping.destTableNewName}
									<div class="py-4 text-center text-sm text-muted-foreground">
										New table will be created with columns from source.
									</div>
								{:else}
									<div class="space-y-1">
										{#each wiz.destColumns as col}
											<div class="flex items-center gap-2 rounded-lg px-3 py-1.5 text-sm">
												<span class="font-medium text-white">{col.name}</span>
												<span class="rounded bg-blue-500/10 px-1.5 py-0.5 text-[10px] text-blue-400">{col.type}</span>
											</div>
										{/each}
									</div>
								{/if}
							</div>
						</div>
					</div>

					<!-- Auto-map button -->
					<div class="mb-4">
						<button
							type="button"
							onclick={() => wiz.autoMapColumns()}
							class="inline-flex items-center gap-2 rounded-lg bg-primary/10 px-4 py-2 text-sm font-medium text-primary transition-colors hover:bg-primary/20"
						>
							<Link2 class="size-4" />
							Auto-map columns by name
						</button>
					</div>

					<!-- Field mappings editor -->
					{#if mapping.fieldMappings.length > 0}
						<div class="rounded-lg border border-white/10">
							<div class="flex items-center justify-between border-b border-white/10 px-4 py-2.5">
								<span class="text-sm font-medium text-white">Column Mappings</span>
								<div class="flex items-center gap-2 text-xs text-muted-foreground">
									<span>{mapping.fieldMappings.filter(f => f.included).length} of {mapping.fieldMappings.length} included</span>
									<button
										type="button"
										onclick={() => {
											const allIn = mapping.fieldMappings.every(f => f.included);
											mapping.fieldMappings.forEach(f => f.included = !allIn);
										}}
										class="text-primary hover:underline"
									>
										{mapping.fieldMappings.every(f => f.included) ? 'Deselect all' : 'Select all'}
									</button>
								</div>
							</div>
							<div class="max-h-80 overflow-y-auto p-2">
								{#each mapping.fieldMappings as field, fidx}
									<div class="flex items-center gap-3 rounded-lg px-3 py-2.5 transition-colors hover:bg-white/5">
										<button
											type="button"
											role="checkbox"
											aria-checked={field.included}
											onclick={() => (field.included = !field.included)}
											class="flex size-4 shrink-0 items-center justify-center rounded border transition-colors aria-checked:border-primary aria-checked:bg-primary aria-checked:text-primary-foreground"
										>
											{#if field.included}
												<svg class="size-3" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3"><path d="M20 6 9 17l-5-5" /></svg>
											{/if}
										</button>

										<div class="flex min-w-0 flex-1 items-center gap-2">
											<div class="flex-1">
												<div class="flex items-center gap-2">
													<span class="text-sm font-medium text-green-400">{field.sourceField}</span>
													<span class="rounded bg-green-500/10 px-1.5 py-0.5 text-[10px] text-green-400">{field.sourceType}</span>
												</div>
											</div>
											<ArrowRight class="size-3.5 shrink-0 text-muted-foreground" />
											<div class="flex-1">
												<div class="flex items-center gap-2">
													<Input
														value={field.targetField ?? ''}
														oninput={(e) => { const t = e.currentTarget as HTMLInputElement; field.targetField = t.value; }}
														class="h-7 text-sm"
														placeholder="target column"
													/>
													{#if field.targetType}
														<span class="shrink-0 rounded bg-blue-500/10 px-1.5 py-0.5 text-[10px] text-blue-400">{field.targetType}</span>
													{/if}
												</div>
											</div>
										</div>
										</div>
								{/each}
							</div>
						</div>
					{/if}
					{/if}
				{/if}
			{/if}
		</div>
	{/if}

	<!-- Step 4: Schedule -->
	{#if wiz.currentStep === 4}
		<div class="rounded-[2rem] bg-[#1e1c2a] p-8 shadow-xl">
			<div class="mb-6">
				<h2 class="mb-1 text-xl font-bold text-white">Schedule Configuration</h2>
				<p class="text-sm text-gray-400">When should this job run?</p>
			</div>
			<div class="space-y-6">
				<!-- Mode tabs -->
				<div class="flex w-fit gap-1 rounded-lg bg-muted p-1" role="tablist">
					{#each ['interval', 'cron', 'one-time'] as mode}
						<button
							type="button"
							role="tab"
							aria-selected={wiz.data.schedule.type === mode}
							onclick={() => (wiz.data.schedule.type = mode as 'interval' | 'cron' | 'one-time')}
							class="rounded-md px-3 py-1.5 text-sm font-medium text-muted-foreground capitalize transition-colors aria-selected:bg-background aria-selected:text-foreground aria-selected:shadow-sm"
							>{mode.replace('-', ' ')}</button
						>
					{/each}
				</div>

				{#if wiz.data.schedule.type === 'interval'}
					<div class="flex items-end gap-3">
						<div class="flex-1 space-y-2">
							<Label for="interval-value">Every</Label>
							<Input
								id="interval-value"
								type="number"
								min="1"
								bind:value={wiz.data.schedule.intervalValue as any}
							/>
						</div>
						<div class="flex-1 space-y-2">
							<Label for="interval-unit">Unit</Label>
							<Select
								type="single"
								value={wiz.data.schedule.intervalUnit}
								onValueChange={(v) =>
									(wiz.data.schedule.intervalUnit = v as 'minutes' | 'hours' | 'days')}
							>
								<SelectTrigger class="w-full" id="interval-unit">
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
					<p class="text-sm text-muted-foreground">
						Runs every {wiz.data.schedule.intervalValue}
						{wiz.data.schedule.intervalUnit}
					</p>
				{/if}

				{#if wiz.data.schedule.type === 'cron'}
					<div class="space-y-3">
						<div class="space-y-2">
							<Label for="cron-expr">Cron Expression</Label>
							<Input
								id="cron-expr"
								placeholder="0 * * * *"
								bind:value={wiz.data.schedule.cronExpression}
							/>
						</div>
						<div class="flex flex-wrap gap-2">
							{#each CRON_PRESETS as preset}
								<Button
									variant="outline"
									size="sm"
									onclick={() => (wiz.data.schedule.cronExpression = preset.expr)}
									>{preset.label}</Button
								>
							{/each}
						</div>
						{#if wiz.data.schedule.cronExpression.trim()}
							<div class="rounded-lg border bg-muted/30 px-3 py-2 text-sm">
								<p>
									<span class="font-medium">Description:</span>
									{getCronDescription(wiz.data.schedule.cronExpression)}
								</p>
							</div>
						{/if}
						{#if wiz.data.schedule.cronExpression.trim()}
							<Button variant="secondary" size="sm" onclick={loadPreview} disabled={previewLoading}>
								{#if previewLoading}
									<Loader class="size-3.5 animate-spin" />
								{/if}
								Preview Schedule
							</Button>
							{#if scheduleNextRuns.length > 0}
								<div class="rounded-lg border">
									<Table>
										<TableHeader>
											<TableRow>
												<TableHead>Next 5 Runs</TableHead>
											</TableRow>
										</TableHeader>
										<TableBody>
											{#each scheduleNextRuns as run}
												<TableRow>
													<TableCell class="font-mono text-xs">{run}</TableCell>
												</TableRow>
											{/each}
										</TableBody>
									</Table>
								</div>
							{/if}
						{/if}
					</div>
				{/if}

				{#if wiz.data.schedule.type === 'one-time'}
					<div class="grid grid-cols-2 gap-3">
						<div class="space-y-2">
							<Label for="one-date">Date</Label>
							<div class="relative">
								<Input id="one-date" type="date" bind:value={wiz.data.schedule.oneTimeDate} />
								<Calendar
									class="pointer-events-none absolute top-1/2 right-2.5 size-4 -translate-y-1/2 text-muted-foreground"
								/>
							</div>
						</div>
						<div class="space-y-2">
							<Label for="one-time">Time</Label>
							<div class="relative">
								<Input id="one-time" type="time" bind:value={wiz.data.schedule.oneTimeTime} />
								<Clock
									class="pointer-events-none absolute top-1/2 right-2.5 size-4 -translate-y-1/2 text-muted-foreground"
								/>
							</div>
						</div>
					</div>
					<div class="space-y-2">
						<Label for="tz">Timezone</Label>
						<div class="relative">
							<Select
								type="single"
								value={wiz.data.schedule.timezone}
								onValueChange={(v) => (wiz.data.schedule.timezone = v as string)}
							>
								<SelectTrigger class="w-full" id="tz">
									<SelectValue />
								</SelectTrigger>
								<SelectContent class="p-2">
									{#each wiz.TIMEZONES as tz}
										<SelectItem value={tz}>{tz}</SelectItem>
									{/each}
								</SelectContent>
							</Select>
							<Globe
								class="pointer-events-none absolute top-1/2 right-8 size-4 -translate-y-1/2 text-muted-foreground"
							/>
						</div>
					</div>
				{/if}
			</div>

			<div class="mt-8 border-t border-white/10 pt-8">
				<div class="mb-4">
					<h3 class="text-lg font-bold text-white">Notifications</h3>
					<p class="text-sm text-gray-400">Configure alerts for this sync job.</p>
				</div>
				<div class="grid gap-6 md:grid-cols-2">
					<div class="space-y-4">
						<div class="flex items-center justify-between rounded-xl border border-white/10 bg-[#15131d] p-4">
							<div class="space-y-0.5">
								<Label class="text-white">Notify on Success</Label>
								<p class="text-xs text-gray-400">Send a message when sync completes successfully</p>
							</div>
							<input type="checkbox" bind:checked={wiz.data.notifyOnSuccess} class="h-4 w-4 rounded border-white/10 bg-[#1e1c2a] text-[#8b79f7]" />
						</div>
						<div class="flex items-center justify-between rounded-xl border border-white/10 bg-[#15131d] p-4">
							<div class="space-y-0.5">
								<Label class="text-white">Notify on Error</Label>
								<p class="text-xs text-gray-400">Send a message when sync fails</p>
							</div>
							<input type="checkbox" bind:checked={wiz.data.notifyOnFailed} class="h-4 w-4 rounded border-white/10 bg-[#1e1c2a] text-[#8b79f7]" />
						</div>
					</div>
					<div class="space-y-3 rounded-xl border border-white/10 bg-[#15131d] p-4">
						<Label class="text-white">Notification Channels</Label>
						<div class="flex flex-col gap-2">
							<label class="flex cursor-pointer items-center gap-3 rounded-lg border border-white/5 bg-[#1e1c2a] p-3 hover:bg-white/5">
								<input type="checkbox" value="discord" bind:group={wiz.data.notificationChannels} class="h-4 w-4 rounded border-white/10 bg-[#15131d] text-[#5865F2]" />
								<MessageCircle class="size-4 text-[#5865F2]" />
								<span class="text-sm font-medium text-white">Discord</span>
							</label>
							<label class="flex cursor-pointer items-center gap-3 rounded-lg border border-white/5 bg-[#1e1c2a] p-3 hover:bg-white/5">
								<input type="checkbox" value="telegram" bind:group={wiz.data.notificationChannels} class="h-4 w-4 rounded border-white/10 bg-[#15131d] text-[#0088cc]" />
								<Bell class="size-4 text-[#0088cc]" />
								<span class="text-sm font-medium text-white">Telegram</span>
							</label>
						</div>
					</div>
				</div>
			</div>
		</div>
	{/if}

	<!-- Step 5: Review -->
	{#if wiz.currentStep === 5}
		<div class="rounded-[2rem] bg-[#1e1c2a] p-8 shadow-xl">
			<div class="mb-6">
				<h2 class="mb-1 text-xl font-bold text-white">Review Configuration</h2>
				<p class="text-sm text-gray-400">Confirm your job settings before saving</p>
			</div>
			<div class="space-y-6">
				<!-- Job Info Summary -->
				<div class="rounded-lg border p-3">
					<h4 class="mb-2 text-sm font-medium">Job Info</h4>
					<div class="grid grid-cols-2 gap-2 text-sm">
						<span class="text-muted-foreground">Name</span>
						<span class="font-medium">{wiz.data.name}</span>
						{#if wiz.data.description}
							<span class="text-muted-foreground">Description</span>
							<span>{wiz.data.description}</span>
						{/if}
						<span class="text-muted-foreground">Sync Mode</span>
						<span class="capitalize">{wiz.data.syncMode === 'full' ? 'Full Sync' : 'Incremental'}</span>
					</div>
				</div>

				<!-- Table Mappings Summary -->
				<div class="rounded-lg border p-3">
					<h4 class="mb-2 text-sm font-medium">Table Mappings</h4>
					<div class="space-y-2">
						{#each wiz.tableMappings as mapping}
							<div class="flex items-center gap-2 rounded-md bg-white/5 px-3 py-2 text-sm">
								<span class="font-medium text-green-400">{mapping.sourceTable}</span>
								<ArrowRight class="size-3.5 text-muted-foreground" />
								<span class="font-medium text-blue-400">{mapping.destTable || mapping.destTableNewName}</span>
								{#if !mapping.destTable && mapping.destTableNewName}
									<span class="rounded bg-blue-500/10 px-1.5 py-0.5 text-[10px] text-blue-400">new</span>
								{/if}
								<span class="ml-auto text-xs text-muted-foreground">{mapping.fieldMappings.filter(f => f.included).length} columns</span>
							</div>
						{/each}
					</div>
				</div>

				<!-- Connections Summary -->
				<div class="grid grid-cols-2 gap-3">
					<div class="rounded-lg border p-3">
						<h4 class="mb-2 text-sm font-medium">Source Connection</h4>
						<p class="text-xs text-muted-foreground">ID: {wiz.data.sourceConnectionId}</p>
					</div>
					<div class="rounded-lg border p-3">
						<h4 class="mb-2 text-sm font-medium">Destination Connection</h4>
						<p class="text-xs text-muted-foreground">ID: {wiz.data.destConnectionId}</p>
					</div>
				</div>

				<!-- Schedule Summary -->
				<div class="rounded-lg border p-3">
					<h4 class="mb-2 text-sm font-medium">Schedule</h4>
					<div class="grid grid-cols-2 gap-2 text-sm">
						{#if wiz.data.schedule.type === 'interval'}
							<span class="text-muted-foreground">Type</span>
							<span>Interval</span>
							<span class="text-muted-foreground">Every</span>
							<span>{wiz.data.schedule.intervalValue} {wiz.data.schedule.intervalUnit}</span>
						{:else if wiz.data.schedule.type === 'cron'}
							<span class="text-muted-foreground">Type</span>
							<span>Cron</span>
							<span class="text-muted-foreground">Expression</span>
							<span class="font-mono">{wiz.data.schedule.cronExpression}</span>
						{:else}
							<span class="text-muted-foreground">Type</span>
							<span>One-time</span>
							<span class="text-muted-foreground">Date</span>
							<span>{wiz.data.schedule.oneTimeDate}</span>
							<span class="text-muted-foreground">Time</span>
							<span>{wiz.data.schedule.oneTimeTime}</span>
							<span class="text-muted-foreground">Timezone</span>
							<span>{wiz.data.schedule.timezone}</span>
						{/if}
					</div>
				</div>

				<!-- Notifications Review -->
				<div class="rounded-lg border p-3">
					<h4 class="mb-2 text-sm font-medium">Notifications</h4>
					<div class="grid grid-cols-2 gap-2 text-sm">
						<span class="text-muted-foreground">On Success</span>
						<span>{wiz.data.notifyOnSuccess ? 'Yes' : 'No'}</span>
						<span class="text-muted-foreground">On Error</span>
						<span>{wiz.data.notifyOnFailed ? 'Yes' : 'No'}</span>
						<span class="text-muted-foreground">Channels</span>
						<span class="capitalize">{wiz.data.notificationChannels.length > 0 ? wiz.data.notificationChannels.join(', ') : 'None'}</span>
					</div>
				</div>

				<!-- Error state -->
				{#if wiz.submitError}
					<div
						class="flex items-center gap-2 rounded-lg border border-destructive/30 bg-destructive/5 px-3 py-2 text-sm text-destructive"
					>
						<AlertCircle class="size-4 shrink-0" />
						{wiz.submitError}
					</div>
				{/if}
			</div>
		</div>
	{/if}

	<!-- Navigation -->
	<div class="mt-8 flex items-center justify-between border-t border-white/5 pt-6">
		<div>
			{#if wiz.currentStep > 1}
				<button
					class="flex items-center gap-1.5 rounded-full bg-white/5 px-6 py-2.5 text-sm font-medium text-white transition-colors hover:bg-white/10"
					onclick={goBack}
				>
					<ChevronLeft class="size-4" />
					Back
				</button>
			{:else}
				<button
					class="flex items-center gap-1.5 rounded-full bg-white/5 px-6 py-2.5 text-sm font-medium text-white transition-colors hover:bg-white/10"
					onclick={() => goto(`/jobs/${jobId}`)}
				>
					Cancel
				</button>
			{/if}
		</div>
		<div class="flex gap-3">
			{#if wiz.currentStep < 5}
				<button
					class="flex items-center gap-1.5 rounded-full bg-[#8b79f7] px-6 py-2.5 text-sm font-bold text-white shadow-[0_5px_15px_-3px_rgba(139,121,247,0.4)] transition-transform hover:scale-105 disabled:opacity-50 disabled:hover:scale-100"
					onclick={goNext}
					disabled={!wiz.stepValid}
				>
					Next
					<ChevronRight class="size-4" />
				</button>
			{:else}
				<button
					class="flex items-center gap-1.5 rounded-full bg-white/5 px-6 py-2.5 text-sm font-medium text-white transition-colors hover:bg-white/10 disabled:opacity-50"
					onclick={() => handleSubmit(false)}
					disabled={wiz.isSubmitting}
				>
					{#if wiz.isSubmitting}
						<Loader class="size-4 animate-spin" />
					{/if}
					Save as Draft
				</button>
				<button
					class="flex items-center gap-1.5 rounded-full bg-[#8b79f7] px-6 py-2.5 text-sm font-bold text-white shadow-[0_5px_15px_-3px rgba(139,121,247,0.4)] transition-transform hover:scale-105 disabled:opacity-50 disabled:hover:scale-100"
					onclick={() => handleSubmit(true)}
					disabled={wiz.isSubmitting}
				>
					{#if wiz.isSubmitting}
						<Loader class="size-4 animate-spin" />
					{/if}
					Save & Activate
				</button>
			{/if}
		</div>
	</div>

	{/if}
</div>

import { apiGet, apiPost, apiPut } from '$lib/api';
import type { Connection } from '$lib/types';

export interface FieldMapping {
	sourceField: string;
	sourceType: string;
	included: boolean;
	targetField?: string;
	targetType?: string;
}

export interface ScheduleConfig {
	type: 'interval' | 'cron' | 'one-time';
	intervalValue: number;
	intervalUnit: string;
	cronExpression: string;
	oneTimeDate: string;
	oneTimeTime: string;
	timezone: string;
}

export interface TableMapping {
	sourceTable: string;
	destTable: string;
	destTableNewName: string;
	fieldMappings: FieldMapping[];
}

export interface JobFormData {
	name: string;
	description: string;
	syncMode: string;
	sourceConnectionId: string;
	sourceTable: string;
	destConnectionId: string;
	destTable: string;
	destTableNew: string;
	fieldMappings: FieldMapping[];
	schedule: ScheduleConfig;
	notifyOnSuccess: boolean;
	notifyOnFailed: boolean;
	notificationChannels: string[];
}

const DEFAULT_FORM: JobFormData = {
	name: '',
	description: '',
	syncMode: 'full',
	sourceConnectionId: '',
	sourceTable: '',
	destConnectionId: '',
	destTable: '',
	destTableNew: '',
	fieldMappings: [],
	schedule: {
		type: 'interval',
		intervalValue: 30,
		intervalUnit: 'minutes',
		cronExpression: '',
		oneTimeDate: '',
		oneTimeTime: '',
		timezone: Intl.DateTimeFormat().resolvedOptions().timeZone,
	},
	notifyOnSuccess: false,
	notifyOnFailed: false,
	notificationChannels: [],
};

export const TIMEZONES = (() => {
	const zones = Intl.supportedValuesOf?.('timeZone') ?? [
		'UTC', 'America/New_York', 'America/Chicago', 'America/Denver', 'America/Los_Angeles',
		'Europe/London', 'Europe/Paris', 'Europe/Berlin', 'Europe/Moscow',
		'Asia/Tokyo', 'Asia/Shanghai', 'Asia/Kolkata', 'Asia/Dubai',
		'Australia/Sydney', 'Pacific/Auckland',
	];
	return zones;
})();

export function createWizardStore(prefill?: Partial<JobFormData>) {
	let data = $state<JobFormData>(structuredClone({ ...DEFAULT_FORM, ...prefill }));
	let currentStep = $state<number>(1);
	let sourceConnections = $state<Connection[]>([]);
	let destConnections = $state<Connection[]>([]);
	let sourceTables = $state<string[]>([]);
	let destTables = $state<string[]>([]);
	let loadingSources = $state<boolean>(false);
	let loadingDests = $state<boolean>(false);
	let loadingTables = $state<boolean>(false);

	// Table mapping state
	let tableMappings = $state<TableMapping[]>([]);
	let sourceColumns = $state<{ name: string; type: string }[]>([]);
	let destColumns = $state<{ name: string; type: string }[]>([]);
	let loadingSourceColumns = $state<boolean>(false);
	let loadingDestColumns = $state<boolean>(false);
	let selectedMappingIdx = $state<number>(-1);
	let selectedSourceTable = $state<string | null>(null);
	let selectedDestTable = $state<string | null>(null);

	let isSubmitting = $state<boolean>(false);
	let submitError = $state<string | null>(null);

	const stepLabels = $derived(['Job Info', 'Connections & Tables', 'Column Mapping', 'Schedule', 'Review']);

	const nameValid = $derived(data.name.trim().length > 0);
	const connValid = $derived(!!data.sourceConnectionId && !!data.destConnectionId);
	const tableMappingValid = $derived(tableMappings.length > 0 && tableMappings.every(m => m.destTable || m.destTableNewName));
	const scheduleValid = $derived.by(() => {
		const s = data.schedule;
		switch (s.type) {
			case 'interval': return s.intervalValue > 0;
			case 'cron': return s.cronExpression.trim().length > 0;
			case 'one-time': return !!s.oneTimeDate && !!s.oneTimeTime;
			default: return false;
		}
	});

	const stepValid = $derived.by(() => {
		switch (currentStep) {
			case 1: return nameValid;
			case 2: return connValid && tableMappingValid;
			case 3: return true; // column mapping optional
			case 4: return scheduleValid;
			case 5: return true;
			default: return false;
		}
	});

	async function fetchConnections() {
		loadingSources = true;
		loadingDests = true;
		try {
			const list = await apiGet<any>('/connections');
			sourceConnections = list.data || [];
			destConnections = list.data || [];
		} catch {
			sourceConnections = [];
			destConnections = [];
		} finally {
			loadingSources = false;
			loadingDests = false;
		}
	}

	async function fetchSourceTables() {
		if (!data.sourceConnectionId) { sourceTables = []; return; }
		loadingTables = true;
		try {
			sourceTables = await apiGet<string[]>(`/connections/${data.sourceConnectionId}/tables`);
		} catch { sourceTables = []; }
		finally { loadingTables = false; }
	}

	async function fetchDestTables() {
		if (!data.destConnectionId) { destTables = []; return; }
		loadingTables = true;
		try {
			destTables = await apiGet<string[]>(`/connections/${data.destConnectionId}/tables`);
		} catch { destTables = []; }
		finally { loadingTables = false; }
	}

	async function fetchSourceColumns(table: string) {
		if (!data.sourceConnectionId || !table) { sourceColumns = []; return; }
		loadingSourceColumns = true;
		try {
			sourceColumns = await apiGet<{ name: string; type: string }[]>(
				`/connections/${data.sourceConnectionId}/tables/${encodeURIComponent(table)}/columns`
			);
		} catch { sourceColumns = []; }
		finally { loadingSourceColumns = false; }
	}

	async function fetchDestColumns(table: string) {
		if (!data.destConnectionId || !table) { destColumns = []; return; }
		loadingDestColumns = true;
		try {
			destColumns = await apiGet<{ name: string; type: string }[]>(
				`/connections/${data.destConnectionId}/tables/${encodeURIComponent(table)}/columns`
			);
		} catch { destColumns = []; }
		finally { loadingDestColumns = false; }
	}

	function selectSourceTable(table: string | null) {
		selectedSourceTable = table;
		if (table) fetchSourceColumns(table);
		else sourceColumns = [];
	}

	function selectDestTable(table: string | null) {
		selectedDestTable = table;
		if (table) fetchDestColumns(table);
		else destColumns = [];
	}

	function addMapping(src: string, dst: string) {
		// Check if already mapped
		const existing = tableMappings.find(m => m.sourceTable === src);
		if (existing) {
			existing.destTable = dst;
			existing.destTableNewName = '';
			return;
		}
		// Auto-match columns
		const fms: FieldMapping[] = [];
		if (data.sourceConnectionId) {
			// We'll fetch columns later — for now empty
		}
		tableMappings = [...tableMappings, {
			sourceTable: src,
			destTable: dst,
			destTableNewName: '',
			fieldMappings: [],
		}];
		setSelectedMapping(tableMappings.length - 1);
	}

	function addNewDestMapping(src: string, newName: string) {
		const existing = tableMappings.find(m => m.sourceTable === src);
		if (existing) {
			existing.destTable = '';
			existing.destTableNewName = newName;
			return;
		}
		tableMappings = [...tableMappings, {
			sourceTable: src,
			destTable: '',
			destTableNewName: newName,
			fieldMappings: [],
		}];
		setSelectedMapping(tableMappings.length - 1);
	}

	function removeMapping(src: string) {
		tableMappings = tableMappings.filter(m => m.sourceTable !== src);
		if (selectedMappingIdx >= tableMappings.length) {
			setSelectedMapping(tableMappings.length - 1);
		}
	}

	async function setSelectedMapping(idx: number) {
		selectedMappingIdx = idx;
		if (idx >= 0 && idx < tableMappings.length) {
			const m = tableMappings[idx];
			// Fetch columns for both sides
			await fetchSourceColumns(m.sourceTable);
			if (m.destTable) await fetchDestColumns(m.destTable);
		} else {
			sourceColumns = [];
			destColumns = [];
		}
	}

	function autoMapColumns() {
		if (selectedMappingIdx < 0) return;
		const m = tableMappings[selectedMappingIdx];
		if (!m.destTable && !m.destTableNewName) return;

		// Map source columns → dest columns by name match
		async function doAuto() {
			const srcCols = sourceColumns.length > 0 ? sourceColumns : await fetchSourceCols(m.sourceTable);
			let dstCols: { name: string; type: string }[];
			if (m.destTable) {
				dstCols = destColumns.length > 0 ? destColumns : await fetchDestCols(m.destTable);
			} else {
				// New table — use source columns
				dstCols = srcCols.map(c => ({ ...c }));
			}

			m.fieldMappings = srcCols.map(sc => {
				const match = dstCols.find(dc => dc.name === sc.name);
				return {
					sourceField: sc.name,
					sourceType: sc.type,
					included: true,
					targetField: match ? match.name : sc.name,
					targetType: match ? match.type : sc.type,
				};
			});
		}
		doAuto();
	}

	async function fetchSourceCols(table: string): Promise<{ name: string; type: string }[]> {
		try {
			return await apiGet<{ name: string; type: string }[]>(
				`/connections/${data.sourceConnectionId}/tables/${encodeURIComponent(table)}/columns`
			);
		} catch { return []; }
	}

	async function fetchDestCols(table: string): Promise<{ name: string; type: string }[]> {
		try {
			return await apiGet<{ name: string; type: string }[]>(
				`/connections/${data.destConnectionId}/tables/${encodeURIComponent(table)}/columns`
			);
		} catch { return []; }
	}

	async function schedulePreview(): Promise<{ description: string; nextRuns: string[] } | null> {
		if (!scheduleValid) return null;
		try {
			return await apiPost('/jobs/schedule-preview', { schedule: data.schedule });
		} catch {
			return null;
		}
	}

	async function save(activate: boolean, jobId?: string): Promise<{ id?: string; error?: string }> {
		isSubmitting = true;
		submitError = null;

		// Flatten table mappings to sourceTable/destTable strings
		data.sourceTable = tableMappings.map(m => m.sourceTable).join(',');
		data.destTable = tableMappings.map(m => m.destTable || m.destTableNewName).join(',');

		// Flatten field mappings — if 1 mapping, use array; else use object mapped by source table
		let fieldMapping: string | undefined;
		if (tableMappings.length === 1) {
			fieldMapping = JSON.stringify(tableMappings[0].fieldMappings);
		} else if (tableMappings.length > 1) {
			const mappingsRecord: Record<string, FieldMapping[]> = {};
			for (const m of tableMappings) {
				mappingsRecord[m.sourceTable] = m.fieldMappings;
			}
			fieldMapping = JSON.stringify(mappingsRecord);
		}

		// Transform to backend snake_case format
		const body: Record<string, unknown> = {
			name: data.name,
			description: data.description || null,
			source_connection_id: data.sourceConnectionId,
			source_table: data.sourceTable,
			destination_connection_id: data.destConnectionId,
			destination_table: data.destTable,
			field_mapping: fieldMapping || null,
			sync_mode: data.syncMode || 'full',
			schedule_type: data.schedule.type === 'interval' ? 'interval' : data.schedule.type === 'cron' ? 'cron' : 'one_time',
			schedule_config: buildScheduleConfig(data.schedule),
			timezone: data.schedule.timezone || 'UTC',
			status: activate ? 'active' : 'draft',
			notify_on_success: data.notifyOnSuccess,
			notify_on_failed: data.notifyOnFailed,
			notification_channels: data.notificationChannels.join(','),
		};

		try {
			const job = jobId
				? await apiPut<{ id: string }>(`/jobs/${jobId}`, body)
				: await apiPost<{ id: string }>('/jobs', body);
			return { id: job.id };
		} catch (err: unknown) {
			const msg = err instanceof Error ? err.message : 'Failed to save job';
			submitError = msg;
			return { error: msg };
		} finally {
			isSubmitting = false;
		}
	}

	function buildScheduleConfig(sched: ScheduleConfig): string {
		switch (sched.type) {
			case 'interval':
				return JSON.stringify({ value: sched.intervalValue, unit: sched.intervalUnit });
			case 'cron':
				return JSON.stringify({ expression: sched.cronExpression });
			case 'one-time':
				return JSON.stringify({ date: sched.oneTimeDate, time: sched.oneTimeTime });
			default:
				return '{}';
		}
	}

	return {
		get data() { return data; },
		set data(v) { data = v; },
		get currentStep() { return currentStep; },
		set currentStep(v) { currentStep = v; },
		get sourceConnections() { return sourceConnections; },
		get destConnections() { return destConnections; },
		get sourceTables() { return sourceTables; },
		get destTables() { return destTables; },
		get loadingSources() { return loadingSources; },
		get loadingDests() { return loadingDests; },
		get loadingTables() { return loadingTables; },
		get isSubmitting() { return isSubmitting; },
		get submitError() { return submitError; },
		get stepLabels() { return stepLabels; },
		get nameValid() { return nameValid; },
		get connValid() { return connValid; },
		get tableMappingValid() { return tableMappingValid; },
		get scheduleValid() { return scheduleValid; },
		get stepValid() { return stepValid; },
		get TIMEZONES() { return TIMEZONES; },
		get tableMappings() { return tableMappings; },
		set tableMappings(v) { tableMappings = v; },
		get sourceColumns() { return sourceColumns; },
		get destColumns() { return destColumns; },
		get loadingSourceColumns() { return loadingSourceColumns; },
		get loadingDestColumns() { return loadingDestColumns; },
		get selectedMappingIdx() { return selectedMappingIdx; },
		set selectedMappingIdx(v) { selectedMappingIdx = v; },
		get selectedSourceTable() { return selectedSourceTable; },
		set selectedSourceTable(v) { selectedSourceTable = v; },
		get selectedDestTable() { return selectedDestTable; },
		set selectedDestTable(v) { selectedDestTable = v; },
		fetchConnections,
		fetchSourceTables,
		fetchDestTables,
		fetchSourceColumns,
		fetchDestColumns,
		selectSourceTable,
		selectDestTable,
		addMapping,
		addNewDestMapping,
		removeMapping,
		setSelectedMapping,
		autoMapColumns,
		schedulePreview,
		save,
		setSyncAllTables: () => {
			tableMappings = [{ sourceTable: '*', destTable: '*', destTableNewName: '', fieldMappings: [] }];
		}
	};
}

export type WizardStore = ReturnType<typeof createWizardStore>;

const WEEKDAYS = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday'];
const MONTHS = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December'];

function describeCron(expr: string): string {
	const parts = expr.trim().split(/\s+/);
	if (parts.length !== 5) return 'Invalid cron expression (need 5 fields)';

	const [min, hour, dom, month, dow] = parts;

	if (parts.every(p => p === '*')) return 'Every minute of every day';

	const mins = min === '*' ? 'every minute' : `min ${min}`;
	const hrs = hour === '*' ? 'every hour' : `hour ${hour}`;
	const days = dom === '*' ? 'every day' : `day ${dom}`;
	const months = month === '*' ? 'every month' : MONTHS[parseInt(month) - 1] || `month ${month}`;
	const weekdays = dow === '*' ? '' : `on ${WEEKDAYS[parseInt(dow)] || dow}`;

	if (min === '0' && hour === '*' && dom === '*' && month === '*' && dow === '*') return 'Every hour at minute 0';
	if (min === '0' && hour !== '*' && dom === '*' && month === '*' && dow === '*') return `Daily at ${hour}:00`;
	if (min === '0' && hour !== '*' && dom === '*' && month === '*' && dow !== '*') return `Every ${WEEKDAYS[parseInt(dow)]} at ${hour}:00`;
	if (min === '0' && hour !== '*' && dom !== '*' && month === '*' && dow === '*') return `Day ${dom} of month at ${hour}:00`;

	return `At ${hrs}, ${mins}, ${days}, ${months} ${weekdays}`;
}

export function getCronDescription(expr: string): string {
	if (!expr.trim()) return 'Enter a cron expression';
	return describeCron(expr);
}

export const CRON_PRESETS = [
	{ label: 'Every hour', expr: '0 * * * *' },
	{ label: 'Daily midnight', expr: '0 0 * * *' },
	{ label: 'Weekly Monday', expr: '0 0 * * 1' },
	{ label: 'Monthly 1st', expr: '0 0 1 * *' },
];

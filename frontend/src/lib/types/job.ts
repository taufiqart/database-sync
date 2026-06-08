export interface Connection {
	id: string;
	name: string;
	type: string;
	host?: string;
	port?: number;
	database?: string;
}

export interface ColumnInfo {
	name: string;
	type: string;
	nullable: boolean;
}

export interface TableInfo {
	name: string;
	columns: ColumnInfo[];
}

export interface FieldMapping {
	sourceField: string;
	sourceType: string;
	included: boolean;
}

export type ScheduleType = 'interval' | 'cron' | 'one-time';

export interface ScheduleConfig {
	type: ScheduleType;
	intervalValue: number;
	intervalUnit: 'minutes' | 'hours' | 'days';
	cronExpression: string;
	oneTimeDate: string;
	oneTimeTime: string;
	timezone: string;
}

export interface JobFormData {
	name: string;
	description: string;
	syncMode: 'full' | 'incremental';
	sourceConnectionId: string;
	sourceTable: string;
	destConnectionId: string;
	destTable: string;
	destTableNew: string;
	fieldMappings: FieldMapping[];
	schedule: ScheduleConfig;
}

export interface JobResponse {
	id: string;
	name: string;
	description: string;
	syncMode: 'full' | 'incremental';
	sourceConnectionId: string;
	sourceTable: string;
	destConnectionId: string;
	destTable: string;
	fieldMappings: FieldMapping[];
	schedule: ScheduleConfig;
	status: string;
	createdAt: string;
	updatedAt: string;
}

export interface User {
	id: string;
	full_name: string;
	email: string;
	role: string;
	avatar?: string;
}

export type ConnectionType = 'mysql' | 'postgresql' | 'mongodb' | 'sqlite';
export type ConnectionStatus = 'online' | 'offline' | 'unknown';

export interface Connection {
	id: number;
	name: string;
	type: ConnectionType;
	host: string;
	port: number;
	database_name: string;
	username: string;
	ssl_enabled: boolean;
	use_ssh: boolean;
	ssh_host?: string;
	ssh_port?: number;
	ssh_user?: string;
	status: ConnectionStatus;
	created_at: string;
	updated_at: string;
}

export interface ConnectionForm {
	name: string;
	type: string;
	host: string;
	port: number;
	username: string;
	password: string;
	database_name: string;
	ssl_enabled: boolean;
	use_ssh: boolean;
	ssh_host: string;
	ssh_port: number;
	ssh_user: string;
	ssh_password?: string;
	ssh_key?: string;
}

export type JobStatus = 'active' | 'inactive' | 'error';

export interface Job {
	id: number;
	name: string;
	source_connection_id: number;
	target_connection_id: number;
	source_connection?: { id: string; name: string; database_name?: string; type?: string };
	destination_connection?: { id: string; name: string; database_name?: string; type?: string };
	schedule_type?: string;
	schedule_config?: string | Record<string, unknown>;
	status: JobStatus;
	notify_on_success?: boolean;
	notify_on_failed?: boolean;
	notification_channels?: string;
	last_run_at: string | null;
	next_run_at: string | null;
	created_at: string;
	updated_at: string;
}

export type ExecutionStatus = 'success' | 'failed' | 'running' | 'cancelled';

export interface Execution {
	id: number;
	job_id: number;
	job_name: string;
	status: ExecutionStatus;
	started_at: string;
	finished_at: string | null;
	rows_processed: number;
	error_message: string | null;
	logs?: string | null;
}

export interface TrendDay {
	date: string;
	success: number;
	failed: number;
}

export interface RecentActivity {
	job_name: string;
	status: string;
	triggered_at: string;
}

export interface DashboardStats {
	total_jobs_active: number;
	jobs_success_24h: number;
	jobs_failed_24h: number;
	jobs_running_now: number;
	trend_7_days: TrendDay[];
	recent_activity: RecentActivity[];
}

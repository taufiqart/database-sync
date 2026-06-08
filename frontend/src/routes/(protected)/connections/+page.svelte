<script lang="ts">
	import { onMount } from 'svelte';
	import { apiGet, apiPost, apiPut, apiDelete } from '$lib/api';
	import type { Connection, ConnectionForm } from '$lib/types';
	import { Card, CardContent, CardHeader, CardTitle } from '$lib/components/ui/card';
	import { Button } from '$lib/components/ui/button';
	import { Badge } from '$lib/components/ui/badge';
	import { Input } from '$lib/components/ui/input';
	import {
		Dialog,
		DialogContent,
		DialogDescription,
		DialogFooter,
		DialogHeader,
		DialogTitle
	} from '$lib/components/ui/dialog';
	import { Select, SelectContent, SelectItem, SelectTrigger } from '$lib/components/ui/select';
	import {
		Database,
		Plus,
		Pencil,
		Trash2,
		Loader2,
		Zap,
		Server,
		HardDrive,
		Container
	} from '@lucide/svelte';

	let connections = $state<Connection[]>([]);
	let loading = $state(true);
	let error = $state<string | null>(null);

	// Modal state
	let showModal = $state(false);
	let editingConnection = $state<Connection | null>(null);
	let saving = $state(false);
	let testing = $state(false);
	let testResult = $state<{ ok: boolean; message: string } | null>(null);

	import { toast } from 'svelte-sonner';

	// Delete dialog state
	let showDeleteDialog = $state(false);
	let deletingConnection = $state<Connection | null>(null);
	let deleting = $state(false);

	// Form state
	let form = $state<ConnectionForm>({
		name: '',
		type: 'mysql',
		host: 'localhost',
		port: 3306,
		username: 'root',
		password: '',
		database_name: '',
		ssl_enabled: false,
		use_ssh: false,
		ssh_host: '',
		ssh_port: 22,
		ssh_user: '',
		ssh_password: '',
		ssh_key: ''
	});

	let sshAuthMethod = $state<'password' | 'key'>('password');

	const portMap: Record<string, number> = {
		mysql: 3306,
		postgresql: 5432,
		mongodb: 27017,
		sqlite: 0
	};

	const dbIcons: Record<string, typeof Database> = {
		mysql: Database,
		postgresql: Server,
		mongodb: Container,
		sqlite: HardDrive
	};

	onMount(async () => {
		try {
			const res = await apiGet<any>('/connections');
			connections = res.data || [];
		} catch (e) {
			error = e instanceof Error ? e.message : 'Failed to load connections';
		} finally {
			loading = false;
		}
	});

	function openAddModal() {
		editingConnection = null;
		form = {
			name: '',
			type: 'mysql',
			host: 'localhost',
			port: 3306,
			username: 'root',
			password: '',
			database_name: '',
			ssl_enabled: false,
			use_ssh: false,
			ssh_host: '',
			ssh_port: 22,
			ssh_user: '',
			ssh_password: '',
			ssh_key: ''
		};
		sshAuthMethod = 'password';
		testResult = null;
		showModal = true;
	}

	function openEditModal(conn: Connection) {
		editingConnection = conn;
		form = {
			name: conn.name,
			type: conn.type,
			host: conn.host,
			port: conn.port,
			username: conn.username,
			password: '',
			database_name: conn.database_name,
			ssl_enabled: conn.ssl_enabled,
			use_ssh: conn.use_ssh || false,
			ssh_host: conn.ssh_host || '',
			ssh_port: conn.ssh_port || 22,
			ssh_user: conn.ssh_user || '',
			ssh_password: '',
			ssh_key: ''
		};
		sshAuthMethod = 'password';
		testResult = null;
		showModal = true;
	}

	function closeModal() {
		showModal = false;
		editingConnection = null;
	}

	function handleTypeChange(type: string) {
		form.type = type;
		if (!editingConnection) {
			form.port = portMap[type] || 3306;
		}
	}

	async function handleTestConnection() {
		testing = true;
		testResult = null;
		try {
			const payload = editingConnection ? { id: editingConnection.id, ...form } : { ...form };
			const result = await apiPost<{ ok: boolean; message: string }>('/connections/test', payload);
			testResult = result;
			if (result.ok) {
				toast.success('Connection test successful');
			} else {
				toast.error(`Test failed: ${result.message}`);
			}
		} catch (e) {
			const msg = e instanceof Error ? e.message : 'Connection test failed';
			testResult = {
				ok: false,
				message: msg
			};
			toast.error(`Test failed: ${msg}`);
		} finally {
			testing = false;
		}
	}

	async function handleSave() {
		saving = true;
		try {
			if (editingConnection) {
				const updated = await apiPut<Connection>(`/connections/${editingConnection.id}`, form);
				connections = connections.map((c) => (c.id === updated.id ? updated : c));
				toast.success('Connection updated successfully');
			} else {
				const created = await apiPost<Connection>('/connections', form);
				connections = [...connections, created];
				toast.success('Connection created successfully');
			}
			closeModal();
		} catch (e) {
			console.error('Failed to save connection', e);
			toast.error(e instanceof Error ? e.message : 'Failed to save connection');
		} finally {
			saving = false;
		}
	}

	function openDeleteDialog(conn: Connection) {
		deletingConnection = conn;
		showDeleteDialog = true;
	}

	async function handleDelete() {
		if (!deletingConnection) return;
		deleting = true;
		try {
			await apiDelete(`/connections/${deletingConnection.id}`);
			connections = connections.filter((c) => c.id !== deletingConnection!.id);
			showDeleteDialog = false;
			deletingConnection = null;
			toast.success('Connection deleted successfully');
		} catch (e) {
			console.error('Failed to delete connection', e);
			toast.error(e instanceof Error ? e.message : 'Failed to delete connection');
		} finally {
			deleting = false;
		}
	}

	function statusDotColor(status: string): string {
		switch (status) {
			case 'online':
				return 'bg-[#00e6a8] text-[#00e6a8]';
			case 'offline':
				return 'bg-rose-500 text-rose-500';
			default:
				return 'bg-gray-400 text-gray-400';
		}
	}

	function typeLabel(type: string): string {
		switch (type) {
			case 'mysql':
				return 'MySQL';
			case 'postgresql':
				return 'PostgreSQL';
			case 'mongodb':
				return 'MongoDB';
			case 'sqlite':
				return 'SQLite';
			default:
				return type;
		}
	}
</script>

<div class="mx-auto space-y-8 p-4 pt-4 sm:p-6 lg:p-8">
	<!-- Page Header -->
	<div class="flex items-center justify-between">
		<div>
			<h1 class="text-2xl font-bold tracking-tight text-white">Connections</h1>
			<p class="mt-1 text-sm text-gray-400">Manage your database connections</p>
		</div>
		<button
			class="flex items-center gap-2 rounded-full bg-[#8b79f7] px-6 py-2.5 text-sm font-bold text-white shadow-[0_5px_15px_-3px_rgba(139,121,247,0.4)] transition-transform hover:scale-105"
			onclick={openAddModal}
		>
			<Plus class="size-4" />
			Add Connection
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
				<p class="mb-2 text-lg font-bold text-white">Failed to load connections</p>
				<p class="mb-6 text-sm text-gray-400">{error}</p>
				<button
					class="rounded-full bg-white/10 px-6 py-2 text-sm font-medium text-white transition-colors hover:bg-white/20"
					onclick={() => window.location.reload()}>Retry</button
				>
			</div>
		</div>
		<!-- Empty -->
	{:else if connections.length === 0}
		<div class="flex min-h-[40vh] items-center justify-center">
			<div class="rounded-[2rem] border border-dashed border-white/20 p-12 text-center">
				<div class="mx-auto mb-4 flex h-20 w-20 items-center justify-center rounded-3xl bg-white/5">
					<Database class="size-10 text-[#8b79f7]" />
				</div>
				<h3 class="mb-2 text-xl font-bold text-white">No connections yet</h3>
				<p class="mb-6 max-w-xs text-sm text-gray-400">
					Add your first database connection to get started and set up data syncing.
				</p>
				<button
					class="mx-auto flex items-center gap-2 rounded-full bg-[#8b79f7] px-6 py-2.5 text-sm font-bold text-white shadow-[0_5px_15px_-3px_rgba(139,121,247,0.4)] transition-transform hover:scale-105"
					onclick={openAddModal}
				>
					<Plus class="size-4" />
					Add Connection
				</button>
			</div>
		</div>
		<!-- Connection Grid -->
	{:else}
		<div class="grid gap-6 sm:grid-cols-2 xl:grid-cols-3">
			{#each connections as conn}
				{@const Icon = dbIcons[conn.type] || Database}
				<div
					class="relative flex flex-col rounded-[2rem] bg-[#1e1c2a] p-6 shadow-xl transition-transform hover:-translate-y-2"
				>
					<div class="flex items-start justify-between">
						<div class="flex items-center gap-4">
							<div
								class="flex h-12 w-12 items-center justify-center rounded-2xl bg-white/5 text-[#8b79f7]"
							>
								<Icon class="size-6" />
							</div>
							<div>
								<h3 class="text-base font-bold text-white">{conn.name}</h3>
								<p class="text-xs text-gray-400">{typeLabel(conn.type)}</p>
							</div>
						</div>
						<div class="flex items-center gap-2">
							<div
								class="{statusDotColor(
									conn.status
								)} h-2 w-2 rounded-full shadow-[0_0_8px_currentColor]"
							></div>
							<span class="text-[10px] tracking-wider text-gray-300 uppercase">{conn.status}</span>
						</div>
					</div>

					<div class="mt-6 flex flex-col gap-3 text-xs text-gray-400">
						<div class="flex items-center gap-3">
							<Server class="size-4 shrink-0 text-white/30" />
							<span>{conn.host}{conn.port ? `:${conn.port}` : ''}</span>
						</div>
						<div class="flex items-center gap-3">
							<Database class="size-4 shrink-0 text-white/30" />
							<span>{conn.database_name || '-'}</span>
						</div>
					</div>

					<div class="mt-8 flex items-center justify-end gap-3 border-t border-white/5 pt-4">
						<button
							class="flex items-center gap-1.5 rounded-full bg-white/5 px-4 py-2 text-xs font-medium text-white transition-colors hover:bg-[#8b79f7]"
							onclick={() => openEditModal(conn)}
						>
							<Pencil class="size-3.5" />
							Edit
						</button>
						<button
							class="flex items-center gap-1.5 rounded-full bg-white/5 px-4 py-2 text-xs font-medium text-rose-400 transition-colors hover:bg-rose-500 hover:text-white"
							onclick={() => openDeleteDialog(conn)}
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

<!-- Add/Edit Connection Modal -->
<Dialog bind:open={showModal}>
	<DialogContent class="p-6 sm:max-w-lg">
		<DialogHeader>
			<DialogTitle>{editingConnection ? 'Edit Connection' : 'Add Connection'}</DialogTitle>
			<DialogDescription>
				{editingConnection
					? 'Update your database connection details'
					: 'Fill in the details to connect to your database'}
			</DialogDescription>
		</DialogHeader>

		<div class="grid gap-4 py-2">
			<!-- Name -->
			<div class="space-y-2">
				<label for="conn-name" class="text-sm font-medium text-foreground">Name</label>
				<Input id="conn-name" placeholder="My Database" bind:value={form.name} />
			</div>

			<!-- Type -->
			<div class="space-y-2">
				<label for="conn-type" class="text-sm font-medium text-foreground">Type</label>
				<Select
					bind:value={form.type}
					onValueChange={(v) => {
						if (v) handleTypeChange(v);
					}}
					type="single"
				>
					<SelectTrigger class="w-full">
						{typeLabel(form.type)}
					</SelectTrigger>
					<SelectContent class="p-2">
						<SelectItem value="mysql">MySQL</SelectItem>
						<SelectItem value="postgresql">PostgreSQL</SelectItem>
						<SelectItem value="mongodb">MongoDB</SelectItem>
						<SelectItem value="sqlite">SQLite</SelectItem>
					</SelectContent>
				</Select>
			</div>

			<!-- Host + Port -->
			<div class="grid grid-cols-3 gap-4">
				<div class="col-span-2 space-y-2">
					<label for="conn-host" class="text-sm font-medium text-foreground">Host</label>
					<Input id="conn-host" placeholder="localhost" bind:value={form.host} />
				</div>
				<div class="space-y-2">
					<label for="conn-port" class="text-sm font-medium text-foreground">Port</label>
					<Input
						id="conn-port"
						type="number"
						value={form.port}
						oninput={(e) => {
							form.port = parseInt((e.target as HTMLInputElement).value) || 0;
						}}
					/>
				</div>
			</div>

			<!-- Database Name -->
			<div class="space-y-2">
				<label for="conn-db" class="text-sm font-medium text-foreground">Database Name</label>
				<Input id="conn-db" placeholder="mydb" bind:value={form.database_name} />
			</div>

			<!-- Username + Password -->
			<div class="grid grid-cols-2 gap-4">
				<div class="space-y-2">
					<label for="conn-user" class="text-sm font-medium text-foreground">Username</label>
					<Input id="conn-user" placeholder="root" bind:value={form.username} />
				</div>
				<div class="space-y-2">
					<label for="conn-pass" class="text-sm font-medium text-foreground">Password</label>
					<Input
						id="conn-pass"
						type="password"
						placeholder="Enter password"
						bind:value={form.password}
					/>
				</div>
			</div>

			<!-- SSL Toggle -->
			<div class="flex items-center gap-2">
				<input
					id="conn-ssl"
					type="checkbox"
					checked={form.ssl_enabled}
					onchange={(e) => (form.ssl_enabled = (e.target as HTMLInputElement).checked)}
					class="h-4 w-4 rounded border border-border bg-background"
				/>
				<label for="conn-ssl" class="text-sm font-medium text-foreground">Use SSL</label>
			</div>

			<!-- SSH Toggle -->
			<div class="flex items-center gap-2 mt-2">
				<input
					id="conn-ssh"
					type="checkbox"
					checked={form.use_ssh}
					onchange={(e) => (form.use_ssh = (e.target as HTMLInputElement).checked)}
					class="h-4 w-4 rounded border border-border bg-background"
				/>
				<label for="conn-ssh" class="text-sm font-medium text-foreground">Use SSH Tunnel</label>
			</div>

			{#if form.use_ssh}
				<div class="mt-4 space-y-4 rounded-lg border border-white/10 bg-white/5 p-4">
					<h4 class="text-sm font-semibold text-white">SSH Tunnel Configuration</h4>
					<div class="grid grid-cols-3 gap-4">
						<div class="col-span-2 space-y-2">
							<label for="ssh-host" class="text-sm font-medium text-foreground">SSH Host</label>
							<Input id="ssh-host" placeholder="ssh.example.com" bind:value={form.ssh_host} />
						</div>
						<div class="space-y-2">
							<label for="ssh-port" class="text-sm font-medium text-foreground">SSH Port</label>
							<Input
								id="ssh-port"
								type="number"
								value={form.ssh_port}
								oninput={(e) => {
									form.ssh_port = parseInt((e.target as HTMLInputElement).value) || 22;
								}}
							/>
						</div>
					</div>
					<div class="space-y-2">
						<label for="ssh-user" class="text-sm font-medium text-foreground">SSH Username</label>
						<Input id="ssh-user" placeholder="ubuntu" bind:value={form.ssh_user} />
					</div>
					<!-- SSH Auth Method Switch -->
					<div class="flex items-center gap-4 rounded-lg border border-white/10 bg-white/[0.03] p-1.5">
						<button
							type="button"
							class="flex-1 rounded-md px-3 py-1.5 text-xs font-medium transition-all {sshAuthMethod === 'password'
								? 'bg-[#8b79f7] text-white shadow-sm'
								: 'text-gray-400 hover:text-white'}"
							onclick={() => (sshAuthMethod = 'password')}
						>
							Use Password
						</button>
						<button
							type="button"
							class="flex-1 rounded-md px-3 py-1.5 text-xs font-medium transition-all {sshAuthMethod === 'key'
								? 'bg-[#8b79f7] text-white shadow-sm'
								: 'text-gray-400 hover:text-white'}"
							onclick={() => (sshAuthMethod = 'key')}
						>
							Use SSH Key
						</button>
					</div>

					{#if sshAuthMethod === 'password'}
						<div class="space-y-2">
							<label for="ssh-pass" class="text-sm font-medium text-foreground">SSH Password</label>
							<Input id="ssh-pass" type="password" placeholder="(Optional)" bind:value={form.ssh_password} />
						</div>
					{:else}
						<div class="space-y-2">
							<label for="ssh-key" class="text-sm font-medium text-foreground">SSH Private Key</label>
							<textarea
								id="ssh-key"
								placeholder="(Optional)"
								bind:value={form.ssh_key}
								class="flex min-h-[80px] w-full rounded-md border border-input bg-transparent px-3 py-2 text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50 font-mono"
							></textarea>
						</div>
					{/if}
				</div>
			{/if}

			<!-- Test Result -->
			{#if testResult}
				<div
					class="rounded-lg border px-3 py-2 text-sm {testResult.ok
						? 'border-green-200 bg-green-50 text-green-700 dark:border-green-800 dark:bg-green-950 dark:text-green-400'
						: 'border-red-200 bg-red-50 text-red-600 dark:border-red-800 dark:bg-red-950 dark:text-red-400'}"
				>
					{testResult.message}
				</div>
			{/if}
		</div>

		<DialogFooter class="gap-2 sm:justify-between">
			<Button variant="outline" onclick={handleTestConnection} disabled={testing}>
				<Zap class="mr-1.5 size-4" />
				{testing ? 'Testing...' : 'Test Connection'}
			</Button>
			<div class="flex gap-2">
				<Button variant="ghost" onclick={closeModal}>Cancel</Button>
				<Button onclick={handleSave} disabled={saving}>
					{saving ? 'Saving...' : 'Save'}
				</Button>
			</div>
		</DialogFooter>
	</DialogContent>
</Dialog>

<!-- Delete Confirmation Dialog -->
<Dialog bind:open={showDeleteDialog}>
	<DialogContent class="sm:max-w-md">
		<DialogHeader>
			<DialogTitle>Delete Connection</DialogTitle>
			<DialogDescription>
				Are you sure you want to delete "{deletingConnection?.name}"? This action cannot be undone.
			</DialogDescription>
		</DialogHeader>
		<DialogFooter>
			<Button
				variant="ghost"
				onclick={() => {
					showDeleteDialog = false;
					deletingConnection = null;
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

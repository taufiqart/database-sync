<script lang="ts">
	import { onMount } from 'svelte';
	import { apiGet, apiPost, apiPut, apiDelete } from '$lib/api';
	import {
		Users,
		Plus,
		Pencil,
		Trash2,
		Loader2,
		Mail,
		ShieldAlert,
		BadgeCheck,
		Eye
	} from '@lucide/svelte';
	import {
		Dialog,
		DialogContent,
		DialogDescription,
		DialogFooter,
		DialogHeader,
		DialogTitle
	} from '$lib/components/ui/dialog';
	import { Button } from '$lib/components/ui/button';
	import { Input } from '$lib/components/ui/input';
	import {
		Select,
		SelectContent,
		SelectItem,
		SelectTrigger,
		SelectValue
	} from '$lib/components/ui/select';

	interface User {
		id: string;
		email: string;
		full_name: string;
		role: string;
	}

	let usersList = $state<User[]>([]);
	let loading = $state(true);
	let error = $state<string | null>(null);

	// Modal
	let showModal = $state(false);
	let editingUser = $state<User | null>(null);
	let saving = $state(false);
	let formError = $state<string | null>(null);

	// Form
	let form = $state({
		email: '',
		full_name: '',
		password: '',
		role: 'viewer'
	});

	// Delete
	let showDeleteDialog = $state(false);
	let deletingUser = $state<User | null>(null);
	let deleting = $state(false);

	onMount(async () => {
		try {
			const data = await apiGet<User[]>('/users');
			usersList = data || [];
		} catch (e) {
			error = e instanceof Error ? e.message : 'Failed to load users';
		} finally {
			loading = false;
		}
	});

	function openAddModal() {
		editingUser = null;
		form = { email: '', full_name: '', password: '', role: 'viewer' };
		formError = null;
		showModal = true;
	}

	function openEditModal(user: User) {
		editingUser = user;
		form = { email: user.email, full_name: user.full_name, password: '', role: user.role };
		formError = null;
		showModal = true;
	}

	async function handleSave() {
		saving = true;
		formError = null;
		try {
			if (editingUser) {
				const payload: any = { email: form.email, full_name: form.full_name, role: form.role };
				// Only update password if provided
				if (form.password) payload.password = form.password;

				const updated = await apiPut<User>(`/users/${editingUser.id}`, payload);
				usersList = usersList.map((u) => (u.id === updated.id ? updated : u));
			} else {
				if (!form.password) throw new Error('Password is required for new users');
				const created = await apiPost<User>('/users', form);
				usersList = [...usersList, created];
			}
			showModal = false;
		} catch (e) {
			formError = e instanceof Error ? e.message : 'Failed to save user';
		} finally {
			saving = false;
		}
	}

	function openDeleteDialog(user: User) {
		deletingUser = user;
		showDeleteDialog = true;
	}

	async function handleDelete() {
		if (!deletingUser) return;
		deleting = true;
		try {
			await apiDelete(`/users/${deletingUser.id}`);
			usersList = usersList.filter((u) => u.id !== deletingUser!.id);
			showDeleteDialog = false;
			deletingUser = null;
		} catch (e) {
			console.error('Failed to delete user', e);
		} finally {
			deleting = false;
		}
	}

	function roleIcon(role: string) {
		switch (role) {
			case 'admin':
				return ShieldAlert;
			case 'editor':
				return BadgeCheck;
			default:
				return Eye;
		}
	}

	function roleColor(role: string) {
		switch (role) {
			case 'admin':
				return 'text-rose-400 bg-rose-400/10 border-rose-400/20';
			case 'editor':
				return 'text-blue-400 bg-blue-400/10 border-blue-400/20';
			default:
				return 'text-[#8b79f7] bg-[#8b79f7]/10 border-[#8b79f7]/20';
		}
	}
</script>

<div class="mx-auto space-y-8 p-4 pt-4 sm:p-6 lg:p-8">
	<!-- Page Header -->
	<div class="flex items-center justify-between">
		<div>
			<h1 class="text-2xl font-bold tracking-tight text-white">Users</h1>
			<p class="mt-1 text-sm text-gray-400">Manage dashboard access and user permissions</p>
		</div>
		<button
			class="flex items-center gap-2 rounded-full bg-[#8b79f7] px-6 py-2.5 text-sm font-bold text-white shadow-[0_5px_15px_-3px_rgba(139,121,247,0.4)] transition-transform hover:scale-105"
			onclick={openAddModal}
		>
			<Plus class="size-4" />
			Add User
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
				<p class="mb-2 text-lg font-bold text-white">Failed to load users</p>
				<p class="mb-6 text-sm text-gray-400">{error}</p>
				<button
					class="rounded-full bg-white/10 px-6 py-2 text-sm font-medium text-white transition-colors hover:bg-white/20"
					onclick={() => window.location.reload()}>Retry</button
				>
			</div>
		</div>
		<!-- Empty -->
	{:else if usersList.length === 0}
		<div class="flex min-h-[40vh] items-center justify-center">
			<div class="rounded-[2rem] border border-dashed border-white/20 p-12 text-center">
				<div class="mx-auto mb-4 flex h-20 w-20 items-center justify-center rounded-3xl bg-white/5">
					<Users class="size-10 text-[#8b79f7]" />
				</div>
				<h3 class="mb-2 text-xl font-bold text-white">No users found</h3>
				<p class="mb-6 max-w-xs text-sm text-gray-400">
					Add users to grant them access to this dashboard.
				</p>
				<button
					class="mx-auto flex items-center gap-2 rounded-full bg-[#8b79f7] px-6 py-2.5 text-sm font-bold text-white shadow-[0_5px_15px_-3px_rgba(139,121,247,0.4)] transition-transform hover:scale-105"
					onclick={openAddModal}
				>
					<Plus class="size-4" />
					Add User
				</button>
			</div>
		</div>
		<!-- User Grid -->
	{:else}
		<div class="grid gap-6 sm:grid-cols-2 xl:grid-cols-3">
			{#each usersList as user}
				{@const Icon = roleIcon(user.role)}
				<div
					class="relative flex flex-col rounded-[2rem] bg-[#1e1c2a] p-6 shadow-xl transition-transform hover:-translate-y-2"
				>
					<div class="flex items-start justify-between">
						<div class="flex items-center gap-4">
							<div
								class="flex h-12 w-12 items-center justify-center rounded-full bg-gradient-to-br from-[#8b79f7] to-blue-500 text-xl font-bold text-white shadow-[0_0_15px_rgba(139,121,247,0.4)]"
							>
								{user.full_name
									? user.full_name.charAt(0).toUpperCase()
									: user.email.charAt(0).toUpperCase()}
							</div>
							<div>
								<h3 class="max-w-[150px] truncate text-base font-bold text-white">
									{user.full_name || 'No Name'}
								</h3>
								<p class="text-xs text-gray-400 capitalize">{user.role}</p>
							</div>
						</div>
						<div class="flex items-center gap-2">
							<div
								class="flex items-center gap-1.5 rounded-full border px-2.5 py-1 text-[10px] font-bold tracking-wider uppercase {roleColor(
									user.role
								)}"
							>
								<Icon class="size-3" />
								{user.role}
							</div>
						</div>
					</div>

					<div class="mt-6 flex flex-col gap-3 text-xs text-gray-400">
						<div class="flex items-center gap-3 rounded-xl bg-white/5 p-3">
							<Mail class="size-4 shrink-0 text-white/50" />
							<span class="truncate">{user.email}</span>
						</div>
					</div>

					<div class="mt-6 flex items-center justify-end gap-3 border-t border-white/5 pt-4">
						<button
							class="flex items-center gap-1.5 rounded-full bg-white/5 px-4 py-2 text-xs font-medium text-white transition-colors hover:bg-[#8b79f7]"
							onclick={() => openEditModal(user)}
						>
							<Pencil class="size-3.5" />
							Edit
						</button>
						<button
							class="flex items-center gap-1.5 rounded-full bg-white/5 px-4 py-2 text-xs font-medium text-rose-400 transition-colors hover:bg-rose-500 hover:text-white"
							onclick={() => openDeleteDialog(user)}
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

<!-- Add/Edit Modal -->
<Dialog bind:open={showModal}>
	<DialogContent class="sm:max-w-md">
		<DialogHeader>
			<DialogTitle>{editingUser ? 'Edit User' : 'Add User'}</DialogTitle>
			<DialogDescription>
				{editingUser ? 'Update the user details.' : 'Fill in the details to create a new user.'}
			</DialogDescription>
		</DialogHeader>

		<div class="grid gap-4 py-4">
			<div class="space-y-2">
				<label for="u-name" class="text-sm font-medium">Full Name</label>
				<Input id="u-name" placeholder="John Doe" bind:value={form.full_name} />
			</div>

			<div class="space-y-2">
				<label for="u-email" class="text-sm font-medium">Email Address</label>
				<Input id="u-email" type="email" placeholder="john@example.com" bind:value={form.email} />
			</div>

			<div class="space-y-2">
				<label for="u-role" class="text-sm font-medium">Role</label>
				<Select type="single" bind:value={form.role}>
					<SelectTrigger class="w-full">
						<SelectValue placeholder="Select role" />
					</SelectTrigger>
					<SelectContent class="p-2">
						<SelectItem value="admin">Admin</SelectItem>
						<SelectItem value="editor">Editor</SelectItem>
						<SelectItem value="viewer">Viewer</SelectItem>
					</SelectContent>
				</Select>
			</div>

			<div class="space-y-2">
				<label for="u-pass" class="text-sm font-medium"
					>{editingUser ? 'New Password (Optional)' : 'Password'}</label
				>
				<Input id="u-pass" type="password" placeholder="••••••••" bind:value={form.password} />
			</div>

			{#if formError}
				<div
					class="rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-600 dark:border-red-800 dark:bg-red-950 dark:text-red-400"
				>
					{formError}
				</div>
			{/if}
		</div>

		<DialogFooter>
			<Button variant="ghost" onclick={() => (showModal = false)}>Cancel</Button>
			<Button onclick={handleSave} disabled={saving}>
				{saving ? 'Saving...' : 'Save User'}
			</Button>
		</DialogFooter>
	</DialogContent>
</Dialog>

<!-- Delete Confirmation -->
<Dialog bind:open={showDeleteDialog}>
	<DialogContent class="sm:max-w-md">
		<DialogHeader>
			<DialogTitle>Delete User</DialogTitle>
			<DialogDescription>
				Are you sure you want to delete {deletingUser?.full_name}? They will no longer be able to
				log in.
			</DialogDescription>
		</DialogHeader>
		<DialogFooter>
			<Button
				variant="ghost"
				onclick={() => {
					showDeleteDialog = false;
					deletingUser = null;
				}}>Cancel</Button
			>
			<Button variant="destructive" onclick={handleDelete} disabled={deleting}>
				{deleting ? 'Deleting...' : 'Delete User'}
			</Button>
		</DialogFooter>
	</DialogContent>
</Dialog>

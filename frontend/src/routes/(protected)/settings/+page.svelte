<script lang="ts">
	import { onMount } from 'svelte';
	import { apiGet, apiPost } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { Save, Bell, CheckCircle2, MessageCircle } from '@lucide/svelte';

	let loading = $state(true);
	let saving = $state(false);

	let discordWebhook = $state('');
	let tgBotToken = $state('');
	let tgChatId = $state('');

	onMount(async () => {
		try {
			const res = await apiGet<Record<string, string>>('/users/settings');
			discordWebhook = res.discord_webhook || '';
			tgBotToken = res.telegram_bot_token || '';
			tgChatId = res.telegram_chat_id || '';
		} catch (error) {
			toast.error('Failed to load settings');
		} finally {
			loading = false;
		}
	});

	async function handleSave() {
		saving = true;
		try {
			const payload = {
				discord_webhook: discordWebhook,
				telegram_bot_token: tgBotToken,
				telegram_chat_id: tgChatId
			};
			await apiPost('/users/settings', payload);
			toast.success('Settings saved successfully');
		} catch (error: any) {
			toast.error(error.message || 'Failed to save settings');
		} finally {
			saving = false;
		}
	}
</script>

<div class="mx-auto space-y-8 p-4 pt-4 sm:p-6 lg:p-8">
	<!-- Page Header -->
	<div class="flex items-center justify-between">
		<div>
			<h2 class="text-2xl font-bold text-white">System Settings</h2>
			<p class="text-gray-400">Manage global configurations and notification channels</p>
		</div>
		<button
			onclick={handleSave}
			disabled={saving || loading}
			class="flex items-center gap-2 rounded-xl bg-blue-600 px-4 py-2 font-medium text-white transition-all hover:bg-blue-700 disabled:opacity-50"
		>
			{#if saving}
				<div
					class="h-5 w-5 animate-spin rounded-full border-2 border-white/20 border-t-white"
				></div>
				Saving...
			{:else}
				<Save class="size-5" />
				Save Changes
			{/if}
		</button>
	</div>

	{#if loading}
		<div class="flex h-64 items-center justify-center">
			<div
				class="h-8 w-8 animate-spin rounded-full border-4 border-blue-500 border-t-transparent"
			></div>
		</div>
	{:else}
		<div class="grid gap-6 lg:grid-cols-2">
			<!-- Discord Card -->
			<div class="rounded-2xl border border-white/5 bg-[#1e1c2a] p-6 shadow-xl">
				<div class="mb-6 flex items-center gap-3">
					<div
						class="flex h-10 w-10 items-center justify-center rounded-xl bg-[#5865F2]/20 text-[#5865F2]"
					>
						<MessageCircle class="size-5" />
					</div>
					<div>
						<h3 class="text-lg font-semibold text-white">Discord Notifications</h3>
						<p class="text-sm text-gray-400">Send alerts to a Discord channel</p>
					</div>
				</div>

				<div class="space-y-4">
					<div>
						<label for="discord-webhook" class="mb-2 block text-sm font-medium text-gray-300"
							>Webhook URL</label
						>
						<input
							id="discord-webhook"
							type="text"
							bind:value={discordWebhook}
							placeholder="https://discord.com/api/webhooks/..."
							class="w-full rounded-xl border border-white/10 bg-[#15131d] px-4 py-3 text-white placeholder-gray-600 focus:border-blue-500 focus:ring-1 focus:ring-blue-500 focus:outline-none"
						/>
						<p class="mt-2 text-xs text-gray-500">
							Create a webhook in your Discord channel settings and paste the URL here.
						</p>
					</div>
				</div>
			</div>

			<!-- Telegram Card -->
			<div class="rounded-2xl border border-white/5 bg-[#1e1c2a] p-6 shadow-xl">
				<div class="mb-6 flex items-center gap-3">
					<div
						class="flex h-10 w-10 items-center justify-center rounded-xl bg-[#0088cc]/20 text-[#0088cc]"
					>
						<Bell class="size-5" />
					</div>
					<div>
						<h3 class="text-lg font-semibold text-white">Telegram Notifications</h3>
						<p class="text-sm text-gray-400">Send alerts to a Telegram chat</p>
					</div>
				</div>

				<div class="space-y-4">
					<div>
						<label for="tg-bot-token" class="mb-2 block text-sm font-medium text-gray-300"
							>Bot Token</label
						>
						<input
							id="tg-bot-token"
							type="text"
							bind:value={tgBotToken}
							placeholder="123456789:ABCdefGHIjklMNOpqrsTUVwxyz..."
							class="w-full rounded-xl border border-white/10 bg-[#15131d] px-4 py-3 text-white placeholder-gray-600 focus:border-[#0088cc] focus:ring-1 focus:ring-[#0088cc] focus:outline-none"
						/>
					</div>
					<div>
						<label for="tg-chat-id" class="mb-2 block text-sm font-medium text-gray-300"
							>Chat ID</label
						>
						<input
							id="tg-chat-id"
							type="text"
							bind:value={tgChatId}
							placeholder="-1001234567890"
							class="w-full rounded-xl border border-white/10 bg-[#15131d] px-4 py-3 text-white placeholder-gray-600 focus:border-[#0088cc] focus:ring-1 focus:ring-[#0088cc] focus:outline-none"
						/>
						<p class="mt-2 text-xs text-gray-500">
							The ID of the user or group chat to send messages to.
						</p>
					</div>
				</div>
			</div>
		</div>
	{/if}
</div>

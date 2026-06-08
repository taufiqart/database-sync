<script lang="ts">
	import { auth } from '$lib/stores/auth.svelte';
	import { goto } from '$app/navigation';
	import { Button } from '$lib/components/ui/button';
	import { Input } from '$lib/components/ui/input';
	import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '$lib/components/ui/card';
	import { Zap, Eye, EyeOff } from '@lucide/svelte';

	let email = $state('');
	let password = $state('');
	let loading = $state(false);
	let showPassword = $state(false);
	let error = $state<string | null>(null);

	// Redirect if already authenticated
	if (auth.isAuthenticated) {
		goto('/dashboard');
	}

	async function handleLogin() {
		if (!email || !password) {
			error = 'Email and password are required';
			return;
		}
		loading = true;
		error = null;
		const success = await auth.login(email, password);
		loading = false;
		if (success) {
			goto('/dashboard');
		} else {
			error = auth.loginError || 'Invalid email or password';
		}
	}
</script>

<div class="flex h-full min-h-[calc(100vh-4rem)] items-center justify-center p-4">
	<Card class="w-full max-w-md border-white/5 bg-[#2a273b] p-2 shadow-2xl shadow-purple-900/10 sm:rounded-[2.5rem]">
		<CardHeader class="space-y-3 pb-8 pt-8 text-center">
			<div class="mx-auto mb-4 flex h-16 w-16 items-center justify-center rounded-2xl bg-blue-500 shadow-lg shadow-blue-500/30">
				<Zap class="size-8 fill-white text-white" />
			</div>
			<CardTitle class="text-2xl font-bold text-white">Welcome back</CardTitle>
			<CardDescription class="text-gray-400">Sign in to your SyncDB account</CardDescription>
		</CardHeader>
		<CardContent class="pb-8">
			<form
				onsubmit={(e) => {
					e.preventDefault();
					handleLogin();
				}}
				class="space-y-6"
			>
				{#if error}
					<div class="rounded-xl border border-rose-500/20 bg-rose-500/10 px-4 py-3 text-sm text-rose-400">
						{error}
					</div>
				{/if}
				<div class="space-y-2 text-left">
					<label for="email" class="text-sm font-medium text-gray-300">Email</label>
					<Input
						id="email"
						type="email"
						placeholder="name@example.com"
						bind:value={email}
						disabled={loading}
						required
						class="h-12 rounded-xl border-white/10 bg-[#1e1c2a] px-4 text-white placeholder:text-gray-600 focus-visible:ring-[#8b79f7] focus-visible:ring-offset-0"
					/>
				</div>
				<div class="space-y-2 text-left">
					<label for="password" class="text-sm font-medium text-gray-300">Password</label>
					<div class="relative">
						<Input
							id="password"
							type={showPassword ? 'text' : 'password'}
							placeholder="Enter your password"
							bind:value={password}
							disabled={loading}
							required
							class="h-12 rounded-xl border-white/10 bg-[#1e1c2a] px-4 pr-10 text-white placeholder:text-gray-600 focus-visible:ring-[#8b79f7] focus-visible:ring-offset-0"
						/>
						<button
							type="button"
							class="absolute right-3 top-1/2 -translate-y-1/2 text-gray-500 transition-colors hover:text-white"
							onclick={() => (showPassword = !showPassword)}
							tabindex="-1"
						>
							{#if showPassword}
								<EyeOff class="size-5" />
							{:else}
								<Eye class="size-5" />
							{/if}
						</button>
					</div>
				</div>
				<Button type="submit" class="h-12 w-full rounded-xl bg-[#8b79f7] text-base font-medium text-white shadow-lg shadow-[#8b79f7]/30 transition-all hover:bg-[#7a68e6] hover:shadow-[#8b79f7]/50" disabled={loading}>
					{#if loading}
						<span class="mr-2 inline-block size-5 animate-spin rounded-full border-2 border-current border-t-transparent"></span>
						Signing in...
					{:else}
						Sign in
					{/if}
				</Button>
			</form>
		</CardContent>
	</Card>
</div>

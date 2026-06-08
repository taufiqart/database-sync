<script lang="ts">
	import { page } from '$app/stores';
	import { goto } from '$app/navigation';
	import { Button } from '$lib/components/ui/button';
	import { Zap, ArrowLeft } from '@lucide/svelte';

	let status = $derived($page.status);
	let message = $derived(
		status === 404
			? 'Halaman tidak ditemukan'
			: 'Terjadi kesalahan'
	);
</script>

<div class="flex min-h-screen items-center justify-center bg-[#1e1c2a] p-4 text-white">
	<div class="mx-auto max-w-md text-center">
		<div class="mx-auto mb-6 flex h-20 w-20 items-center justify-center rounded-full bg-rose-500/20">
			<Zap class="size-10 text-rose-400" />
		</div>

		<h1 class="mb-2 text-6xl font-bold tracking-tight">{status}</h1>
		<p class="mb-2 text-lg font-medium">{message}</p>
		<p class="text-muted-foreground mb-8 text-sm">
			Halaman yang Anda cari tidak tersedia atau telah dipindahkan.
		</p>

		<div class="flex items-center justify-center gap-3">
			<Button onclick={() => goto('/dashboard')} class="gap-2">
				<ArrowLeft class="size-4" />
				Kembali ke Dashboard
			</Button>
			<Button variant="outline" onclick={() => goto('/login')}>
				Login
			</Button>
		</div>
	</div>
</div>

<script lang="ts">
	import { cn } from '$lib/utils.js';
	import Check from '@lucide/svelte/icons/check';

	let {
		steps = $bindable([]) as string[],
		current = $bindable(1),
		onStepClick = (_step: number) => {},
	}: {
		steps: string[];
		current: number;
		onStepClick?: (step: number) => void;
	} = $props();
</script>

<nav aria-label="Job creation progress" class="mb-8">
	<ol class="flex items-center gap-0 w-full">
		{#each steps as label, i}
			{@const stepNum = i + 1}
			{@const isCompleted = stepNum < current}
			{@const isCurrent = stepNum === current}
			{@const isFuture = stepNum > current}
			<li class="flex items-center flex-1 min-w-0">
				{#if i > 0}
					<div class={cn('h-px flex-1 mx-2 transition-colors', isCompleted ? 'bg-primary' : 'bg-border')} aria-hidden="true"></div>
				{/if}
				<button
					type="button"
					onclick={() => onStepClick(stepNum)}
					class={cn(
						'flex items-center gap-1.5 text-sm font-medium whitespace-nowrap transition-colors rounded-md px-2 py-1',
						isCompleted && 'text-primary hover:text-primary/80 cursor-pointer',
						isCurrent && 'text-foreground cursor-default',
						isFuture && 'text-muted-foreground cursor-not-allowed',
					)}
					disabled={isFuture}
					aria-current={isCurrent ? 'step' : undefined}
				>
					<span
						class={cn(
							'flex items-center justify-center size-6 rounded-full text-xs font-semibold shrink-0',
							isCompleted && 'bg-primary text-primary-foreground',
							isCurrent && 'bg-primary text-primary-foreground ring-2 ring-ring ring-offset-2',
							isFuture && 'bg-muted text-muted-foreground',
						)}
					>
						{#if isCompleted}
							<Check class="size-3.5" />
						{:else}
							{stepNum}
						{/if}
					</span>
					<span class="hidden sm:inline">{label}</span>
				</button>
			</li>
		{/each}
	</ol>
</nav>

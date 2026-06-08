<script lang="ts">
	import { Select as SelectPrimitive } from 'bits-ui';

	let {
		placeholder = $bindable(''),
		...restProps
	}: SelectPrimitive.ValueProps = $props();
</script>

<SelectPrimitive.Value {placeholder} {...restProps} />

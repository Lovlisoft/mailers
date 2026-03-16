<script>
export default {
	props: {
		loading: { type: Number, default: 0 },
	},
};
</script>

<template>
	<div v-if="loading > 0" class="loader">
		<div class="h-8 w-8 animate-spin rounded-full border-2 border-muted-foreground/30 border-t-foreground"></div>
	</div>
</template>

<script>
import About from "../components/AppAbout.vue";
import CommonMixins from "../mixins/CommonMixins";
import LogoMailerslat from "../components/LogoMailerslat.vue";

export default {
	components: {
		About,
		LogoMailerslat,
	},

	mixins: [CommonMixins],
};
</script>

<template>
	<div class="flex min-h-[50vh] flex-col items-center justify-center p-8">
		<div class="text-center">
			<RouterLink to="/" class="text-foreground no-underline hover:opacity-80 inline-flex flex-col items-center">
				<LogoMailerslat :size="64" :show-text="true" />
				<p class="mt-4 text-xl font-semibold">Página no encontrada</p>
				<p class="mt-2 text-muted-foreground">Haz clic para continuar</p>
			</RouterLink>
		</div>

		<div class="hidden">
			<About />
		</div>
	</div>
</template>

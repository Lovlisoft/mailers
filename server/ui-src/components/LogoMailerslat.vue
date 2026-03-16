<script>
import logoSvg from "../assets/logo-mailers.svg?url";

export default {
	props: {
		customClass: { type: String, default: "" },
		showText: { type: Boolean, default: true },
		size: { type: Number, default: 32 },
		/** Variante "header": logo SVG pegado al borde inferior del header, con borde izquierdo tras el sidebar */
		variant: { type: String, default: "inline" },
	},
	data() {
		return { logoSvg };
	},
};
</script>

<template>
	<!-- Variante header: logo SVG pegado al borde inferior del header (padre debe ser relative) -->
	<template v-if="variant === 'header'">
		<div class="relative md:min-w-[222px] h-[52px]">
			<div class="absolute left-0 min-w-220px">
				<img
					:src="logoSvg"
					alt="mail.ers"
					:class="['h-[36px] w-auto md:h-[80px]', customClass]"
					aria-hidden="true"
				/>
			</div>
		</div>
		
		
	</template>

	<!-- Variante inline: logo emoji + texto para páginas sencillas -->
	<span v-else :class="['inline-flex items-center gap-2 font-apple font-semibold tracking-tight text-foreground no-underline', customClass]">
		<span class="shrink-0 leading-none" :style="{ fontSize: size + 'px' }" aria-hidden="true">📧</span>
		<span v-if="showText" class="hidden text-[1.05rem] sm:inline">mail.ers.lat</span>
	</span>
</template>

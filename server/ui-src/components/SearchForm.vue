<script>
import CommonMixins from "../mixins/CommonMixins";
import { pagination } from "../stores/pagination";
import { Input } from "../components/ui/input";
import { Search, X } from "lucide-vue-next";

export default {
	components: { Input, Search, X },
	mixins: [CommonMixins],
	emits: ["loadMessages"],
	data() {
		return { search: "" };
	},
	watch: {
		$route() {
			this.searchFromURL();
		},
	},
	mounted() {
		this.searchFromURL();
	},
	methods: {
		searchFromURL() {
			const urlParams = new URLSearchParams(window.location.search);
			this.search = urlParams.get("q") ? urlParams.get("q") : "";
		},
		doSearch(e) {
			e.preventDefault();
			pagination.start = 0;
			if (this.search === "") {
				this.$router.push("/");
			} else {
				const urlParams = new URLSearchParams(window.location.search);
				const curr = urlParams.get("q");
				if (curr && curr === this.search) {
					pagination.start = 0;
					this.$emit("loadMessages");
				}
				const p = { q: this.search };
				if (pagination.start > 0) p.start = pagination.start.toString();
				if (pagination.limit !== pagination.defaultLimit) p.limit = pagination.limit.toString();
				const params = new URLSearchParams(p);
				this.$router.push("/search?" + params.toString());
			}
		},
		resetSearch() {
			this.search = "";
			this.$router.push("/");
		},
	},
};
</script>

<template>
	<form
		class="flex w-full max-w-xl items-center gap-0 rounded-full border border-border/80 bg-muted/40 shadow-sm transition-colors focus-within:border-foreground/30 focus-within:bg-background focus-within:ring-2 focus-within:ring-foreground/10"
		@submit="doSearch"
	>
		<span class="flex pl-4 text-muted-foreground">
			<Search class="h-4 w-4" aria-hidden="true" />
		</span>
		<Input
			v-model.trim="search"
			type="text"
			class="h-10 flex-1 border-0 bg-transparent px-3 py-2 text-sm placeholder:text-muted-foreground focus-visible:ring-0 focus-visible:ring-offset-0"
			placeholder="Buscar en el buzón"
			aria-label="Buscar"
		/>
		<button
			v-if="search !== ''"
			type="button"
			class="flex pr-3 text-muted-foreground hover:text-foreground"
			aria-label="Borrar búsqueda"
			@click="resetSearch"
		>
			<X class="h-4 w-4" />
		</button>
		<button
			type="submit"
			class="sr-only"
		>
			Buscar
		</button>
	</form>
</template>

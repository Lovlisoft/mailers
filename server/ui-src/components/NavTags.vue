<script>
import CommonMixins from "../mixins/CommonMixins";
import { mailbox } from "../stores/mailbox";
import { pagination } from "../stores/pagination";
import { ui } from "../stores/ui";
import { Button } from "./ui/button";
import {
	DropdownMenu,
	DropdownMenuContent,
	DropdownMenuItem,
	DropdownMenuTrigger,
} from "./ui/dropdown-menu";
import { Tag, ChevronDown } from "lucide-vue-next";

export default {
	components: {
		Button,
		DropdownMenu,
		DropdownMenuContent,
		DropdownMenuItem,
		DropdownMenuTrigger,
		Tag,
		ChevronDown,
	},

	mixins: [CommonMixins],

	data() {
		return {
			mailbox,
			pagination,
		};
	},

	methods: {
		inSearch(tag) {
			const urlParams = new URLSearchParams(window.location.search);
			const query = urlParams.get("q");
			if (!query) return false;
			const re = new RegExp(`(^|\\s)tag:("${tag}"|${tag}\\b)`, "i");
			return query.match(re);
		},

		toggleTag(e, tag) {
			e.preventDefault();
			const urlParams = new URLSearchParams(window.location.search);
			let query = urlParams.get("q") ? urlParams.get("q") : "";
			const re = new RegExp(`(^|\\s)((-|\\!)?tag:"?${tag}"?)($|\\s)`, "i");
			if (query.match(re)) {
				query = query.replace(re, "$1$4");
			} else {
				if (tag.match(/ /)) tag = `"${tag}"`;
				query = query + " tag:" + tag;
			}
			query = query.trim();
			if (query === "") {
				this.$router.push("/");
			} else {
				const params = new URLSearchParams({
					q: query,
					start: pagination.start.toString(),
					limit: pagination.limit.toString(),
				});
				this.$router.push("/search?" + params.toString());
			}
		},

		toTagUrl(t) {
			if (t.match(/ /)) t = `"${t}"`;
			const p = { q: "tag:" + t };
			if (pagination.limit !== pagination.defaultLimit) {
				p.limit = pagination.limit.toString();
			}
			return "/search?" + new URLSearchParams(p).toString();
		},

		openEditTags() {
			ui.openModals.EditTagsModal = true;
		},
	},
};
</script>

<template>
	<template v-if="mailbox.tags && mailbox.tags.length">
		<div class="mt-4">
			<DropdownMenu>
				<DropdownMenuTrigger as-child>
					<Button variant="outline" size="sm" class="w-full justify-between">
						<Tag class="h-4 w-4" />
						Tags
						<ChevronDown class="h-4 w-4 opacity-50" />
					</Button>
				</DropdownMenuTrigger>
				<DropdownMenuContent align="start" class="w-48">
					<DropdownMenuItem @click="openEditTags">Edit tags</DropdownMenuItem>
					<DropdownMenuItem @click="mailbox.showTagColors = !mailbox.showTagColors">
						{{ mailbox.showTagColors ? "Hide" : "Show" }} tag colors
					</DropdownMenuItem>
				</DropdownMenuContent>
			</DropdownMenu>
		</div>
		<div class="mt-2 flex flex-col gap-1">
			<RouterLink
				v-for="tag in mailbox.tags"
				:key="tag"
				:to="toTagUrl(tag)"
				:style="mailbox.showTagColors ? { borderLeftColor: colorHash(tag), borderLeftWidth: '4px' } : {}"
				class="flex items-center gap-2 rounded-md px-2 py-1.5 text-sm hover:bg-muted"
				:class="inSearch(tag) ? 'bg-muted font-medium' : ''"
				@click="hideNav(); pagination.start = 0"
				@click.meta="toggleTag($event, tag)"
				@click.ctrl="toggleTag($event, tag)"
			>
				<Tag class="h-3.5 w-3.5 shrink-0" />
				{{ tag }}
			</RouterLink>
		</div>
	</template>
</template>

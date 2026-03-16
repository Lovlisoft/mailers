<script>
import CommonMixins from "../mixins/CommonMixins";
import { mailbox } from "../stores/mailbox";
import { limitOptions, pagination } from "../stores/pagination";
import { Button } from "./ui/button";
import {
	Select,
	SelectContent,
	SelectItem,
	SelectTrigger,
	SelectValue,
} from "./ui/select";
import { ChevronLeft, ChevronRight } from "lucide-vue-next";

export default {
	components: {
		Button,
		Select,
		SelectContent,
		SelectItem,
		SelectTrigger,
		SelectValue,
		ChevronLeft,
		ChevronRight,
	},

	mixins: [CommonMixins],

	props: {
		total: { type: Number, default: 0 },
	},

	data() {
		return {
			pagination,
			mailbox,
			limitOptions,
		};
	},

	computed: {
		canPrev() {
			return pagination.start > 0;
		},
		canNext() {
			return this.total > pagination.start + mailbox.messages.length;
		},
		nextMessages() {
			let t = pagination.start + parseInt(pagination.limit, 10);
			if (t > this.total) t = this.total;
			return t;
		},
	},

	methods: {
		changeLimit(val) {
			pagination.limit = parseInt(val, 10);
			pagination.start = 0;
			this.updateQueryParams();
		},

		viewNext() {
			pagination.start = parseInt(pagination.start, 10) + parseInt(pagination.limit, 10);
			this.updateQueryParams();
		},

		viewPrev() {
			let s = pagination.start - pagination.limit;
			if (s < 0) s = 0;
			pagination.start = s;
			this.updateQueryParams();
		},

		updateQueryParams() {
			const path = this.$route.path;
			const p = { ...this.$route.query };
			if (pagination.start > 0) {
				p.start = pagination.start.toString();
			} else {
				delete p.start;
			}
			if (pagination.limit !== pagination.defaultLimit) {
				p.limit = pagination.limit.toString();
			} else {
				delete p.limit;
			}
			const params = new URLSearchParams(p);
			this.$router.push(path + "?" + params.toString());
		},
	},
};
</script>

<template>
	<div class="flex flex-wrap items-center gap-2 text-sm">
		<Select
			:model-value="String(pagination.limit)"
			:disabled="total === 0"
			@update:model-value="changeLimit"
		>
			<SelectTrigger class="h-8 w-[70px]">
				<SelectValue />
			</SelectTrigger>
			<SelectContent>
				<SelectItem v-for="opt in limitOptions" :key="opt" :value="String(opt)">
					{{ opt }}
				</SelectItem>
			</SelectContent>
		</Select>

		<span class="text-muted-foreground">
			<template v-if="total > 0">
				{{ formatNumber(pagination.start + 1) }}-{{ formatNumber(nextMessages) }}
				<small class="opacity-80">of</small>
				{{ formatNumber(total) }}
			</template>
			<span v-else>0 of 0</span>
		</span>

		<div class="flex gap-1">
			<Button
				variant="ghost"
				size="icon"
				class="h-8 w-8 hover:bg-muted"
				:disabled="!canPrev"
				:title="'View previous ' + pagination.limit + ' messages'"
				@click="viewPrev"
			>
				<ChevronLeft class="h-4 w-4" />
			</Button>
			<Button
				variant="ghost"
				size="icon"
				class="h-8 w-8 hover:bg-muted"
				:disabled="!canNext"
				:title="'View next ' + pagination.limit + ' messages'"
				@click="viewNext"
			>
				<ChevronRight class="h-4 w-4" />
			</Button>
		</div>
	</div>
</template>

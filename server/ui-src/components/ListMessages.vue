<script>
import { mailbox } from "../stores/mailbox";
import CommonMixins from "../mixins/CommonMixins";
import dayjs from "dayjs";
import relativeTime from "dayjs/plugin/relativeTime";
import { pagination } from "../stores/pagination";
import { Paperclip, Check } from "lucide-vue-next";

export default {
	components: { Paperclip, Check },

	mixins: [CommonMixins],

	props: {
		loadingMessages: { type: Number, default: 0 },
	},

	data() {
		return {
			mailbox,
			pagination,
		};
	},

	created() {
		dayjs.extend(relativeTime);
	},

	mounted() {
		this.refreshUI();
	},

	methods: {
		refreshUI() {
			window.setTimeout(() => {
				this.$forceUpdate();
				this.refreshUI();
			}, 30000);
		},

		getRelativeCreated(message) {
			return dayjs(message.Created).fromNow();
		},

		getPrimaryEmailTo(message) {
			if (message.To && message.To.length > 0) return message.To[0].Address;
			return "[ Undisclosed recipients ]";
		},

		isSelected(id) {
			return mailbox.selected.indexOf(id) !== -1;
		},

		toggleSelected(e, id) {
			e.preventDefault();
			if (this.isSelected(id)) {
				mailbox.selected = mailbox.selected.filter((ele) => ele !== id);
			} else {
				mailbox.selected.push(id);
			}
		},

		handleCheckboxClick(e, id) {
			e.preventDefault();
			if (e.shiftKey) {
				this.selectRange(e, id);
			} else {
				this.toggleSelected(e, id);
			}
		},

		selectRange(e, id) {
			e.preventDefault();
			let selecting = false;
			const lastSelected = mailbox.selected.length > 0 && mailbox.selected[mailbox.selected.length - 1];
			if (lastSelected === id) {
				mailbox.selected = mailbox.selected.filter((ele) => ele !== id);
				return;
			}
			if (lastSelected === false) {
				mailbox.selected.push(id);
				return;
			}
			for (const d of mailbox.messages) {
				if (selecting) {
					if (!this.isSelected(d.ID)) mailbox.selected.push(d.ID);
					if (d.ID === lastSelected || d.ID === id) break;
				} else if (d.ID === id || d.ID === lastSelected) {
					if (!this.isSelected(d.ID)) mailbox.selected.push(d.ID);
					selecting = true;
				}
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
	},
};
</script>

<template>
	<template v-if="mailbox.messages && mailbox.messages.length">
		<div class="flex flex-col divide-y divide-gray-200">
			<RouterLink
				v-for="message in mailbox.messages"
				:id="message.ID"
				:key="'message_' + message.ID"
				:to="'/view/' + message.ID"
				class="message flex items-start gap-3 px-3 py-2 transition-colors hover:bg-gray-50 sm:items-center"
				:class="[
					message.Read ? 'read' : 'unread',
					isSelected(message.ID) ? 'selected bg-gray-100' : '',
				]"
				@click.meta="toggleSelected($event, message.ID)"
				@click.ctrl="toggleSelected($event, message.ID)"
				@click.shift="selectRange($event, message.ID)"
			>
				<div
					class="flex h-5 w-5 shrink-0 items-center justify-center rounded border border-gray-300 cursor-pointer transition-colors hover:border-gray-400"
					:class="isSelected(message.ID) ? 'bg-gray-900 border-gray-900' : 'bg-white'"
					@click.stop.prevent="handleCheckboxClick($event, message.ID)"
				>
					<Check v-if="isSelected(message.ID)" class="h-3 w-3 text-white" stroke-width="3" />
				</div>
				<div class="flex min-w-0 flex-1 flex-col gap-0.5 overflow-hidden sm:flex-row sm:items-center sm:gap-3">
					<div class="flex min-w-0 shrink-0 items-center gap-2 overflow-hidden sm:max-w-[22%] lg:max-w-[20%]">
						<span
							v-if="message.From"
							:class="[
								'truncate',
								message.Read ? 'font-normal text-gray-600' : 'font-semibold text-gray-900',
							]"
						>
							{{ message.From.Name ? message.From.Name : message.From.Address }}
						</span>
					</div>
					<div class="min-w-0 flex-1 overflow-hidden">
						<span
							:class="[
								'truncate block',
								message.Read ? 'font-normal text-gray-600' : 'font-semibold text-gray-900',
							]"
						>
							{{ message.Subject !== "" ? message.Subject : "[ no subject ]" }}
						</span>
						<span v-if="message.Snippet" class="truncate block text-sm text-gray-500">
							{{ message.Snippet }}
						</span>
					</div>
					<div class="flex shrink-0 items-center gap-1.5 text-xs text-gray-500 sm:min-w-[4rem] sm:justify-end">
						<Paperclip v-if="message.Attachments" class="h-3.5 w-3.5 shrink-0" />
						<span>{{ getRelativeCreated(message) }}</span>
						<div v-if="message.Tags.length" class="flex flex-wrap gap-0.5 sm:hidden">
							<RouterLink
								v-for="t in message.Tags"
								:key="t"
								:to="toTagUrl(t)"
								class="rounded px-1 py-0.5 text-[10px] font-medium"
								:style="
									mailbox.showTagColors
										? { backgroundColor: colorHash(t), color: '#fff' }
										: { backgroundColor: 'var(--muted)', color: 'var(--muted-foreground)' }
								"
								@click.stop="pagination.start = 0"
							>
								{{ t }}
							</RouterLink>
						</div>
					</div>
				</div>
				<div v-if="message.Tags.length" class="hidden shrink-0 flex-wrap justify-end gap-0.5 sm:flex lg:min-w-[5rem]">
					<RouterLink
						v-for="t in message.Tags"
						:key="t"
						:to="toTagUrl(t)"
						class="rounded px-1 py-0.5 text-[10px] font-medium"
						:style="
							mailbox.showTagColors
								? { backgroundColor: colorHash(t), color: '#fff' }
								: { backgroundColor: 'var(--muted)', color: 'var(--muted-foreground)' }
						"
						@click.stop="pagination.start = 0"
					>
						{{ t }}
					</RouterLink>
				</div>
			</RouterLink>
		</div>
	</template>
	<template v-else>
		<p class="py-12 text-center text-muted-foreground">
			<span v-if="loadingMessages > 0">Loading messages...</span>
			<template v-else-if="getSearch()">
				No results for <code class="rounded bg-muted px-1">{{ getSearch() }}</code>
			</template>
			<template v-else>No messages in your mailbox</template>
		</p>
	</template>
</template>

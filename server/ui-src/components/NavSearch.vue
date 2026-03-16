<script>
import NavSelected from "./NavSelected.vue";
import AjaxLoader from "./AjaxLoader.vue";
import CommonMixins from "../mixins/CommonMixins";
import { Button } from "./ui/button";
import {
	Dialog,
	DialogContent,
	DialogDescription,
	DialogFooter,
	DialogHeader,
	DialogTitle,
} from "./ui/dialog";
import { mailbox } from "../stores/mailbox";
import { pagination } from "../stores/pagination";
import { ui } from "../stores/ui";
import { ArrowLeft, Eye, Trash2 } from "lucide-vue-next";

export default {
	components: {
		NavSelected,
		AjaxLoader,
		Button,
		Dialog,
		DialogContent,
		DialogDescription,
		DialogFooter,
		DialogHeader,
		DialogTitle,
		ArrowLeft,
		Eye,
		Trash2,
	},

	mixins: [CommonMixins],

	props: {
		modals: { type: Boolean, default: false },
	},

	emits: ["loadMessages"],

	data() {
		return {
			mailbox,
			pagination,
		};
	},

	computed: {
		markAllReadOpen: {
			get() {
				return !!ui.openModals.SearchMarkAllReadModal;
			},
			set(v) {
				ui.openModals.SearchMarkAllReadModal = v;
			},
		},
		deleteAllOpen: {
			get() {
				return !!ui.openModals.SearchDeleteAllModal;
			},
			set(v) {
				ui.openModals.SearchDeleteAllModal = v;
			},
		},
	},

	methods: {
		loadMessages() {
			this.hideNav();
			this.$emit("loadMessages");
		},

		deleteAllMessages() {
			const s = this.getSearch();
			if (!s) return;
			let uri = this.resolve(`/api/v1/search`) + "?query=" + encodeURIComponent(s);
			if (mailbox.timeZone !== "" && (s.indexOf("after:") !== -1 || s.indexOf("before:") !== -1)) {
				uri += "&tz=" + encodeURIComponent(mailbox.timeZone);
			}
			this.delete(uri, false, () => {
				this.$router.push("/");
			});
			this.deleteAllOpen = false;
		},

		markAllRead() {
			const s = this.getSearch();
			if (!s) return;
			let uri = this.resolve(`/api/v1/messages`);
			if (mailbox.timeZone !== "" && (s.indexOf("after:") !== -1 || s.indexOf("before:") !== -1)) {
				uri += "?tz=" + encodeURIComponent(mailbox.timeZone);
			}
			this.put(uri, { read: true, search: s }, () => {
				window.scrollInPlace = true;
				this.loadMessages();
			});
			this.markAllReadOpen = false;
		},

		openMarkAllRead() {
			if (mailbox.skipConfirmations) {
				this.markAllRead();
			} else {
				this.markAllReadOpen = true;
			}
		},

		openDeleteAll() {
			if (mailbox.skipConfirmations) {
				this.deleteAllMessages();
			} else {
				this.deleteAllOpen = true;
			}
		},
	},
};
</script>

<template>
	<template v-if="!modals">
		<div v-if="mailbox.uiConfig.Label" class="mb-2 rounded-md border border-border bg-muted px-3 py-2 text-center text-sm">
			{{ mailbox.uiConfig.Label }}
		</div>

		<div class="flex flex-col gap-1">
			<RouterLink
				to="/"
				class="flex w-full items-center justify-between rounded-md border border-border bg-muted px-3 py-2 text-sm font-medium hover:bg-muted/80"
				@click="pagination.start = 0"
			>
				<span class="flex items-center gap-2">
					<ArrowLeft class="h-4 w-4" />
					Inbox
				</span>
				<span v-if="mailbox.unread" class="rounded-full bg-muted-foreground/20 px-2 py-0.5 text-xs text-muted-foreground">
					{{ formatNumber(mailbox.unread) }}
				</span>
			</RouterLink>

			<template v-if="!mailbox.selected.length">
				<button
					class="flex w-full items-center gap-2 rounded-md px-3 py-2 text-left text-sm hover:bg-muted"
					:disabled="!mailbox.messages_unread"
					@click="openMarkAllRead"
				>
					<Eye class="h-4 w-4" />
					Mark all read
				</button>
				<template v-if="mailbox.uiConfig.MessageRelay && !mailbox.uiConfig.HideDeleteAllButton">
					<button
						class="flex w-full items-center gap-2 rounded-md px-3 py-2 text-left text-sm text-destructive hover:bg-destructive/10"
						:disabled="!mailbox.count"
						@click="openDeleteAll"
					>
						<Trash2 class="h-4 w-4" />
						Delete all
					</button>
				</template>
			</template>

			<NavSelected @load-messages="loadMessages" />
		</div>
	</template>

	<template v-else>
		<Dialog v-model:open="markAllReadOpen">
			<DialogContent>
				<DialogHeader>
					<DialogTitle>Mark all search results as read?</DialogTitle>
					<DialogDescription>
						This will mark {{ formatNumber(mailbox.messages_unread) }} message{{
							mailbox.messages_unread > 1 ? "s" : ""
						}}
						matching <code>{{ getSearch() }}</code> as read.
					</DialogDescription>
				</DialogHeader>
				<DialogFooter>
					<Button variant="outline" @click="markAllReadOpen = false">Cancel</Button>
					<Button @click="markAllRead">Confirm</Button>
				</DialogFooter>
			</DialogContent>
		</Dialog>

		<Dialog v-model:open="deleteAllOpen">
			<DialogContent>
				<DialogHeader>
					<DialogTitle>Delete all messages matching search?</DialogTitle>
					<DialogDescription>
						This will permanently delete {{ formatNumber(mailbox.count) }} message{{
							mailbox.count > 1 ? "s" : ""
						}}
						matching <code>{{ getSearch() }}</code>
					</DialogDescription>
				</DialogHeader>
				<DialogFooter>
					<Button variant="outline" @click="deleteAllOpen = false">Cancel</Button>
					<Button variant="destructive" @click="deleteAllMessages">Delete</Button>
				</DialogFooter>
			</DialogContent>
		</Dialog>
	</template>

	<AjaxLoader :loading="loading" />
</template>

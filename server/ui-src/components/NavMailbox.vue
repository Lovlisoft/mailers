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
import { Mail, RefreshCw, Trash2, Eye } from "lucide-vue-next";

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
		Mail,
		RefreshCw,
		Trash2,
		Eye,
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
				return !!ui.openModals.MarkAllReadModal;
			},
			set(v) {
				ui.openModals.MarkAllReadModal = v;
			},
		},
		deleteAllOpen: {
			get() {
				return !!ui.openModals.DeleteAllModal;
			},
			set(v) {
				ui.openModals.DeleteAllModal = v;
			},
		},
	},

	methods: {
		reloadInbox() {
			const paginationParams = this.getPaginationParams();
			const reload = !paginationParams?.start;
			this.$router.push("/");
			if (reload) this.loadMessages();
		},

		loadMessages() {
			this.hideNav();
			this.$emit("loadMessages");
		},

		markAllRead() {
			this.put(this.resolve(`/api/v1/messages`), { read: true }, () => {
				window.scrollInPlace = true;
				this.loadMessages();
			});
			this.markAllReadOpen = false;
		},

		deleteAllMessages() {
			this.delete(this.resolve(`/api/v1/messages`), false, () => {
				pagination.start = 0;
				this.loadMessages();
			});
			this.deleteAllOpen = false;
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
		<div v-if="mailbox.uiConfig.Label" class="mb-2 rounded-lg bg-muted/50 px-2.5 py-1.5 text-center text-[13px] text-muted-foreground">
			{{ mailbox.uiConfig.Label }}
		</div>

		<div class="flex flex-col gap-0.5 font-apple">
			<button
				class="flex w-full items-center justify-between rounded-lg px-2.5 py-2 text-left text-[13px] font-medium text-foreground hover:bg-muted/60 transition-colors"
				@click="reloadInbox"
			>
				<span class="flex items-center gap-2">
					<Mail v-if="mailbox.connected" class="h-4 w-4 shrink-0 text-muted-foreground" />
					<RefreshCw v-else class="h-4 w-4 shrink-0 animate-spin text-muted-foreground" />
					Inbox
				</span>
				<span
					v-if="mailbox.unread"
					class="rounded-full bg-primary/15 px-2 py-0.5 text-[11px] font-medium text-primary"
				>
					{{ formatNumber(mailbox.unread) }}
				</span>
			</button>

			<template v-if="!mailbox.selected.length">
				<button
					class="flex w-full items-center gap-2 rounded-lg px-2.5 py-2 text-left text-[13px] text-muted-foreground hover:bg-muted/60 hover:text-foreground transition-colors"
					:disabled="!mailbox.unread"
					@click="openMarkAllRead"
				>
					<Eye class="h-3.5 w-3.5 shrink-0" />
					Marcar todo leído
				</button>
				<template v-if="mailbox.uiConfig.MessageRelay && !mailbox.uiConfig.HideDeleteAllButton">
					<button
						class="flex w-full items-center gap-2 rounded-lg px-2.5 py-2 text-left text-[13px] text-destructive hover:bg-destructive/10 transition-colors"
						:disabled="!mailbox.total"
						@click="openDeleteAll"
					>
						<Trash2 class="h-3.5 w-3.5 shrink-0" />
						Borrar todo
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
					<DialogTitle>Mark all messages as read?</DialogTitle>
					<DialogDescription>
						This will mark {{ formatNumber(mailbox.unread) }} message{{ mailbox.unread > 1 ? "s" : "" }}
						as read.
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
					<DialogTitle>Delete all messages?</DialogTitle>
					<DialogDescription>
						This will permanently delete {{ formatNumber(mailbox.total) }} message{{
							mailbox.total > 1 ? "s" : ""
						}}.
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

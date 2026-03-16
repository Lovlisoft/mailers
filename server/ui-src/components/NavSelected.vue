<script>
import AjaxLoader from "./AjaxLoader.vue";
import CommonMixins from "../mixins/CommonMixins";
import { mailbox } from "../stores/mailbox";
import { Button } from "./ui/button";
import { Eye, EyeOff, Trash2, X } from "lucide-vue-next";

export default {
	components: {
		AjaxLoader,
		Button,
		Eye,
		EyeOff,
		Trash2,
		X,
	},

	mixins: [CommonMixins],

	props: {
		compact: { type: Boolean, default: false },
		alwaysVisible: { type: Boolean, default: false },
	},

	emits: ["loadMessages"],

	data() {
		return { mailbox };
	},

	methods: {
		loadMessages() {
			this.$emit("loadMessages");
		},

		markSelectedRead() {
			if (!mailbox.selected.length) return;
			this.put(this.resolve(`/api/v1/messages`), { Read: true, IDs: mailbox.selected }, () => {
				window.scrollInPlace = true;
				this.loadMessages();
			});
		},

		isSelected(id) {
			return mailbox.selected.indexOf(id) !== -1;
		},

		markSelectedUnread() {
			if (!mailbox.selected.length) return;
			this.put(this.resolve(`/api/v1/messages`), { Read: false, IDs: mailbox.selected }, () => {
				window.scrollInPlace = true;
				this.loadMessages();
			});
		},

		deleteMessages() {
			const ids = JSON.parse(JSON.stringify(mailbox.selected));
			if (!ids.length) return;
			this.delete(this.resolve(`/api/v1/messages`), { IDs: ids }, () => {
				window.scrollInPlace = true;
				this.loadMessages();
			});
		},

		selectedHasUnread() {
			if (!mailbox.selected.length) return false;
			for (const i in mailbox.messages) {
				if (this.isSelected(mailbox.messages[i].ID) && !mailbox.messages[i].Read) return true;
			}
			return false;
		},

		selectedHasRead() {
			if (!mailbox.selected.length) return false;
			for (const i in mailbox.messages) {
				if (this.isSelected(mailbox.messages[i].ID) && mailbox.messages[i].Read) return true;
			}
			return false;
		},
	},
};
</script>

<template>
	<div
		v-show="alwaysVisible || mailbox.selected.length"
		:class="[
			'flex items-center gap-1',
			compact ? 'flex-row' : 'mt-2 flex-col gap-1 border-t pt-2',
		]"
	>
		<Button
			variant="ghost"
			:size="compact ? 'icon' : 'sm'"
			:class="compact ? 'h-8 w-8' : 'justify-start'"
			:disabled="!mailbox.selected.length || !selectedHasUnread()"
			:title="'Marcar como leído'"
			@click="markSelectedRead"
		>
			<Eye :class="compact ? 'h-4 w-4' : 'mr-2 h-4 w-4'" />
		</Button>
		<Button
			variant="ghost"
			:size="compact ? 'icon' : 'sm'"
			:class="compact ? 'h-8 w-8' : 'justify-start'"
			:disabled="!mailbox.selected.length || !selectedHasRead()"
			:title="'Marcar como no leído'"
			@click="markSelectedUnread"
		>
			<EyeOff :class="compact ? 'h-4 w-4' : 'mr-2 h-4 w-4'" />
		</Button>
		<Button
			variant="ghost"
			:size="compact ? 'icon' : 'sm'"
			:class="[compact ? 'h-8 w-8' : 'justify-start', 'text-destructive hover:bg-destructive/10 hover:text-destructive']"
			:disabled="!mailbox.selected.length"
			:title="'Eliminar'"
			@click="deleteMessages"
		>
			<Trash2 :class="compact ? 'h-4 w-4' : 'mr-2 h-4 w-4'" />
		</Button>
		<Button
			v-if="mailbox.selected.length"
			variant="ghost"
			:size="compact ? 'icon' : 'sm'"
			:class="compact ? 'h-8 w-8' : 'justify-start'"
			:title="'Cancelar selección'"
			@click="mailbox.selected = []"
		>
			<X :class="compact ? 'h-4 w-4' : 'mr-2 h-4 w-4'" />
		</Button>
	</div>

	<AjaxLoader :loading="loading" />
</template>

<script>
import CommonMixins from "../mixins/CommonMixins";
import { mailbox } from "../stores/mailbox";
import { ui } from "../stores/ui";
import { Button } from "./ui/button";
import {
	Dialog,
	DialogContent,
	DialogDescription,
	DialogFooter,
	DialogHeader,
	DialogTitle,
} from "./ui/dialog";
import { Input } from "./ui/input";

export default {
	components: {
		Button,
		Dialog,
		DialogContent,
		DialogDescription,
		DialogFooter,
		DialogHeader,
		DialogTitle,
		Input,
	},

	mixins: [CommonMixins],

	data() {
		return {
			mailbox,
			editableTags: [],
			validTagRe: /^([a-zA-Z0-9\- ._@]){1,100}$/,
			tagToDelete: false,
		};
	},

	computed: {
		editTagsOpen: {
			get() {
				return !!ui.openModals.EditTagsModal;
			},
			set(v) {
				ui.openModals.EditTagsModal = v;
			},
		},
	},

	watch: {
		"mailbox.tags": {
			handler(tags) {
				this.editableTags = [];
				tags.forEach((t) => {
					this.editableTags.push({ before: t, after: t });
				});
			},
			deep: true,
		},
	},

	methods: {
		validTag(t) {
			if (!t.after.match(/^([a-zA-Z0-9\- ._@]){1,100}$/)) return false;
			const lower = t.after.toLowerCase();
			for (let x = 0; x < this.editableTags.length; x++) {
				if (this.editableTags[x].before !== t.before && lower === this.editableTags[x].before.toLowerCase()) {
					return false;
				}
			}
			return true;
		},

		renameTag(t) {
			if (!this.validTag(t) || t.before === t.after) return;
			this.put(this.resolve(`/api/v1/tags/` + encodeURI(t.before)), { Name: t.after }, () => {});
		},

		deleteTag() {
			this.delete(this.resolve(`/api/v1/tags/` + encodeURI(this.tagToDelete.before)), null, () => {
				this.tagToDelete = false;
			});
		},

		resetTagEdit(t) {
			for (let x = 0; x < this.editableTags.length; x++) {
				if (
					this.editableTags[x].before !== t.before &&
					this.editableTags[x].before !== this.editableTags[x].after
				) {
					this.editableTags[x].after = this.editableTags[x].before;
				}
			}
		},
	},
};
</script>

<template>
	<Dialog v-model:open="editTagsOpen">
		<DialogContent class="max-w-lg">
			<DialogHeader>
				<DialogTitle>Edit tags</DialogTitle>
				<DialogDescription>
					Renaming a tag will update the tag for all messages. Deleting a tag will only delete the tag
					itself, and not any messages which had the tag.
				</DialogDescription>
			</DialogHeader>
			<div class="space-y-3 py-4">
				<div v-for="(t, i) in editableTags" :key="'tag_' + i" class="flex gap-2">
					<Input
						v-model.trim="t.after"
						:class="!validTag(t) ? 'border-destructive' : ''"
						@keydown.enter="renameTag(t)"
						@keydown.esc="t.after = t.before"
						@focus="resetTagEdit(t)"
					/>
					<div class="flex shrink-0 gap-1">
						<Button
							v-if="t.before !== t.after"
							@click="renameTag(t)"
						>
							Save
						</Button>
						<template v-else>
							<Button
								:variant="tagToDelete?.before === t.before ? 'destructive' : 'outline'"
								@click="!tagToDelete ? (tagToDelete = t) : deleteTag()"
								@blur="tagToDelete = false"
							>
								{{ tagToDelete?.before === t.before ? "Confirm?" : "Delete" }}
							</Button>
						</template>
					</div>
				</div>
				<p v-if="editableTags.some((t) => !validTag(t))" class="text-sm text-destructive">
					Invalid tag name
				</p>
			</div>
			<DialogFooter>
				<Button variant="outline" @click="editTagsOpen = false">Close</Button>
			</DialogFooter>
		</DialogContent>
	</Dialog>
</template>

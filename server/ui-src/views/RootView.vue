<script>
import HomepageView from "./HomepageView.vue";
import MailboxView from "./MailboxView.vue";
import { auth } from "../stores/auth";

export default {
	components: { HomepageView, MailboxView },
	computed: {
		showHomepage() {
			return auth.saasMode && auth.loaded && !auth.user;
		},
		showMailbox() {
			return !auth.saasMode || auth.user;
		},
	},
};
</script>

<template>
	<HomepageView v-if="showHomepage" />
	<MailboxView v-else-if="showMailbox" />
	<div v-else class="flex min-h-screen items-center justify-center">
		<div class="h-8 w-8 animate-spin rounded-full border-2 border-gray-200 border-t-gray-600" />
	</div>
</template>

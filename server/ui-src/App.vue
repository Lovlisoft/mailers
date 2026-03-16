<script>
import CommonMixins from "./mixins/CommonMixins";
import Favicon from "./components/AppFavicon.vue";
import AppBadge from "./components/AppBadge.vue";
import Notifications from "./components/AppNotifications.vue";
import EditTags from "./components/EditTags.vue";
import { TooltipProvider } from "./components/ui/tooltip";
import { mailbox } from "./stores/mailbox";
import { auth, setAuthFromWebUI, setMe, clearAuth } from "./stores/auth";
import axios from "axios";

export default {
	components: {
		Favicon,
		AppBadge,
		Notifications,
		EditTags,
		TooltipProvider,
	},

	mixins: [CommonMixins],

	data() {
		return { auth };
	},

	watch: {
		$route() {
			// hide mobile menu on URL change
			this.hideNav();
		},
	},

	beforeMount() {
		// load global config
		this.get(this.resolve("/api/v1/webui"), false, (response) => {
			mailbox.uiConfig = response.data;
			setAuthFromWebUI(response.data);

			if (mailbox.uiConfig.Label) {
				document.title = document.title + " - " + mailbox.uiConfig.Label;
			} else {
				document.title = document.title + " - " + location.hostname;
			}

			// SaaS: load current user and mailboxes
			if (auth.saasMode) {
				axios
					.get(this.resolve("/api/v1/auth/me"))
					.then((res) => setMe(res.data))
					.catch(() => {
						clearAuth();
						auth.loaded = true;
					});
			}
		});
	},
};
</script>

<template>
	<div class="flex min-h-0 flex-1 flex-col overflow-hidden">
		<TooltipProvider>
			<RouterView class="flex min-h-0 flex-1 flex-col overflow-hidden" />
			<Favicon />
			<AppBadge />
			<Notifications />
			<EditTags />
		</TooltipProvider>
	</div>
</template>

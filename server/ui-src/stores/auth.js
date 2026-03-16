import { reactive } from "vue";

export const auth = reactive({
	saasMode: false,
	user: null,
	mailbox: null,
	mailboxes: [],
	loaded: false,
});

export function setAuthFromWebUI(webui) {
	auth.saasMode = !!webui?.SaaSMode;
	if (!auth.saasMode) auth.loaded = true;
}

export function setMe(data) {
	auth.user = data.user || null;
	auth.mailbox = data.mailbox || null;
	auth.mailboxes = data.mailboxes || [];
	auth.loaded = true;
}

export function clearAuth() {
	auth.user = null;
	auth.mailbox = null;
	auth.mailboxes = [];
}

export function isLoggedIn() {
	return !!auth.user;
}

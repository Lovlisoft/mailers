<script>
import CommonMixins from "../mixins/CommonMixins";
import { Button } from "./ui/button";
import { mailbox } from "../stores/mailbox";
import { pagination } from "../stores/pagination";
import { X, Mail } from "lucide-vue-next";

export default {
	components: { Button, X, Mail },

	mixins: [CommonMixins],

	inject: ["eventBus"],

	data() {
		return {
			pagination,
			mailbox,
			toastMessage: false,
			reconnectRefresh: false,
			socketURI: false,
			socketLastConnection: 0,
			socketBreaks: 0,
			pauseNotifications: false,
			version: false,
			clientErrors: [],
		};
	},

	mounted() {
		const d = document.getElementById("app");
		if (d) this.version = d.dataset.version;

		const proto = location.protocol === "https:" ? "wss" : "ws";
		this.socketURI = proto + "://" + document.location.host + this.resolve(`/api/events`);

		this.socketBreakReset();
		this.connect();

		mailbox.notificationsSupported =
			window.isSecureContext && "Notification" in window && Notification.permission !== "denied";
		mailbox.notificationsEnabled = mailbox.notificationsSupported && Notification.permission === "granted";

		this.errorNotificationCron();
	},

	methods: {
		connect() {
			const ws = new WebSocket(this.socketURI);
			ws.onmessage = (e) => {
				let response;
				try {
					response = JSON.parse(e.data);
				} catch {
					return;
				}

				if (response.Type === "new" && response.Data) {
					this.eventBus.emit("new", response.Data);
					for (const i in response.Data.Tags) {
						if (mailbox.tags.findIndex((e) => e.toLowerCase() === response.Data.Tags[i].toLowerCase()) < 0) {
							mailbox.tags.push(response.Data.Tags[i]);
							mailbox.tags.sort((a, b) => a.toLowerCase().localeCompare(b.toLowerCase()));
						}
					}
					if (!this.pauseNotifications) {
						this.pauseNotifications = true;
						const from = response.Data.From !== null ? response.Data.From.Address : "[unknown]";
						this.browserNotify("New mail from: " + from, response.Data.Subject);
						this.setMessageToast(response.Data);
						window.setTimeout(() => {
							this.pauseNotifications = false;
						}, 2000);
					}
				} else if (response.Type === "prune") {
					window.scrollInPlace = true;
					mailbox.refresh = true;
					window.setTimeout(() => (mailbox.refresh = false), 500);
					this.eventBus.emit("prune");
				} else if (response.Type === "stats" && response.Data) {
					mailbox.total = response.Data.Total;
					mailbox.unread = response.Data.Unread;
					if (this.version !== response.Data.Version) location.reload();
				} else if (response.Type === "delete" && response.Data) {
					this.eventBus.emit("delete", response.Data);
				} else if (response.Type === "update" && response.Data) {
					this.eventBus.emit("update", response.Data);
				} else if (response.Type === "truncate") {
					this.eventBus.emit("truncate");
				} else if (response.Type === "error") {
					this.addClientError(response.Data);
				}
			};

			ws.onopen = () => {
				mailbox.connected = true;
				this.socketLastConnection = Date.now();
				if (this.reconnectRefresh) {
					this.reconnectRefresh = false;
					mailbox.refresh = true;
					window.setTimeout(() => (mailbox.refresh = false), 500);
				}
			};

			ws.onclose = () => {
				if (this.socketLastConnection === 0) {
					console.log("Unable to connect to websocket");
					return;
				}
				if (mailbox.connected) this.socketBreaks++;
				mailbox.connected = false;
				if (this.socketBreaks > 3) {
					console.log("Unstable websocket connection");
					return;
				}
				this.reconnectRefresh = Date.now() - this.socketLastConnection > 5000;
				setTimeout(() => this.connect(), 1000);
			};

			ws.onerror = () => ws.close();
		},

		socketBreakReset() {
			window.setTimeout(() => {
				this.socketBreaks = 0;
				this.socketBreakReset();
			}, 15000);
		},

		browserNotify(title, message) {
			if (!("Notification" in window) || Notification.permission !== "granted") return;
			new Notification(title, { body: message, icon: this.resolve("/notification.png") });
		},

		setMessageToast(m) {
			if (mailbox.notificationsEnabled || this.toastMessage) return;
			this.toastMessage = m;
			setTimeout(() => {
				if (this.toastMessage?.ID === m.ID) this.toastMessage = false;
			}, 5000);
		},

		closeToast() {
			this.toastMessage = false;
		},

		addClientError(d) {
			d.expire = Date.now() + 5000;
			this.clientErrors.push(d);
		},

		errorNotificationCron() {
			window.setTimeout(() => {
				this.clientErrors = this.clientErrors.filter((err) => err.expire >= Date.now());
				this.errorNotificationCron();
			}, 1000);
		},

		dismissError(i) {
			this.clientErrors.splice(i, 1);
		},
	},
};
</script>

<template>
	<div class="fixed bottom-4 right-4 z-50 flex flex-col gap-2">
		<div
			v-for="(error, i) in clientErrors"
			:key="'error_' + i"
			class="flex max-w-sm flex-col rounded-lg border bg-background shadow-lg"
		>
			<div class="flex items-center justify-between gap-2 border-b px-3 py-2">
				<div
					class="h-3 w-3 rounded-full"
					:class="error.Level === 'warning' ? 'bg-amber-500' : 'bg-destructive'"
				></div>
				<strong class="flex-1 text-sm">{{ error.Type }}</strong>
				<span class="text-xs text-muted-foreground">{{ error.IP }}</span>
				<Button variant="ghost" size="icon" class="h-6 w-6" @click="dismissError(i)">
					<X class="h-4 w-4" />
				</Button>
			</div>
			<div class="px-3 py-2 text-sm">{{ error.Message }}</div>
		</div>

		<div
			v-if="toastMessage"
			class="flex max-w-sm flex-col rounded-lg border bg-background shadow-lg"
		>
			<div class="flex items-center justify-between gap-2 border-b px-3 py-2">
				<Mail class="h-4 w-4 text-foreground" />
				<strong class="flex-1 text-sm">
					<RouterLink :to="'/view/' + toastMessage.ID" class="hover:opacity-90" @click="closeToast">
						New message
					</RouterLink>
				</strong>
				<Button variant="ghost" size="icon" class="h-6 w-6" @click="closeToast">
					<X class="h-4 w-4" />
				</Button>
			</div>
			<RouterLink
				:to="'/view/' + toastMessage.ID"
				class="block truncate px-3 py-2 text-sm text-muted-foreground hover:bg-muted/50"
				@click="closeToast"
			>
				{{ toastMessage.Subject !== "" ? toastMessage.Subject : "[ no subject ]" }}
			</RouterLink>
		</div>
	</div>
</template>

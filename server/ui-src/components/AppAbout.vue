<script>
import AjaxLoader from "./AjaxLoader.vue";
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
import { Info, Settings as SettingsIcon, Bell } from "lucide-vue-next";

export default {
	components: {
		AjaxLoader,
		Button,
		Dialog,
		DialogContent,
		DialogDescription,
		DialogFooter,
		DialogHeader,
		DialogTitle,
		Info,
		SettingsIcon,
		Bell,
	},

	mixins: [CommonMixins],

	props: {
		modals: { type: Boolean, default: false },
	},

	data() {
		return { mailbox, ui };
	},

	computed: {
		appInfoOpen: {
			get() {
				return !!ui.openModals.AppInfoModal;
			},
			set(v) {
				ui.openModals.AppInfoModal = v;
			},
		},
		enableNotificationsOpen: {
			get() {
				return !!ui.openModals.EnableNotificationsModal;
			},
			set(v) {
				ui.openModals.EnableNotificationsModal = v;
			},
		},
	},

	methods: {
		loadInfo() {
			this.get(this.resolve("/api/v1/info"), false, (response) => {
				mailbox.appInfo = response.data;
				this.appInfoOpen = true;
			});
		},

		requestNotifications() {
			if (!("Notification" in window)) {
				alert("This browser does not support desktop notifications");
			} else if (Notification.permission !== "denied") {
				Notification.requestPermission().then((permission) => {
					if (permission === "granted") {
						mailbox.notificationsEnabled = true;
					}
					this.enableNotificationsOpen = false;
				});
			}
		},

		openSettings() {
			ui.openModals.SettingsModal = true;
		},

		openEnableNotifications() {
			this.enableNotificationsOpen = true;
		},
	},
};
</script>

<template>
	<template v-if="!modals">
		<div class="flex items-center justify-between gap-2 py-2">
			<Button variant="ghost" size="sm" class="text-muted-foreground" @click="loadInfo">
				<Info class="mr-1 h-4 w-4" />
				About
			</Button>
			<div class="flex gap-1">
				<Button
					v-if="mailbox.connected && mailbox.notificationsSupported && !mailbox.notificationsEnabled"
					variant="ghost"
					size="icon"
					class="h-8 w-8"
					title="Enable browser notifications"
					@click="openEnableNotifications"
				>
					<Bell class="h-4 w-4" />
				</Button>
				<Button
					variant="ghost"
					size="icon"
					class="h-8 w-8"
					title="Configuración"
					@click="ui.openModals.SettingsModal = true"
				>
					<SettingsIcon class="h-4 w-4" />
				</Button>
			</div>
		</div>
	</template>

	<template v-else>
		<Dialog v-model:open="appInfoOpen">
			<DialogContent class="max-w-2xl max-h-[90vh] overflow-y-auto bg-white">
				<DialogHeader>
					<DialogTitle>
						mail.ers.lat
						<code class="ml-1.5 rounded bg-gray-100 px-1.5 py-0.5 text-sm font-normal">v{{ mailbox.appInfo.Version }}</code>
					</DialogTitle>
				</DialogHeader>
				<div v-if="mailbox.appInfo.RuntimeStats" class="space-y-4">
					<div v-if="mailbox.appInfo.LatestVersion && mailbox.appInfo.LatestVersion !== 'disabled'">
						<div
							v-if="mailbox.appInfo.LatestVersion && mailbox.appInfo.Version !== mailbox.appInfo.LatestVersion"
							class="rounded-lg border border-amber-500/50 bg-amber-500/10 p-3"
						>
							<a
								:href="'https://github.com/axllent/mailpit/releases/tag/' + mailbox.appInfo.LatestVersion"
								target="_blank"
								rel="noopener"
								class="font-medium text-amber-700 dark:text-amber-400"
							>
								A new version ({{ mailbox.appInfo.LatestVersion }}) is available.
							</a>
						</div>
					</div>
					<div class="grid gap-4 sm:grid-cols-2">
						<div class="flex flex-col gap-2">
							<Button as="a" :href="resolve('/api/v1/')" target="_blank" class="w-full">
								OpenAPI / Swagger API documentation
							</Button>
							<div class="grid grid-cols-2 gap-2">
								<Button variant="outline" as="a" href="https://github.com/axllent/mailpit" target="_blank" class="w-full">
									Github
								</Button>
								<Button variant="outline" as="a" href="https://mailpit.axllent.org/docs/" target="_blank" class="w-full">
									Documentation
								</Button>
							</div>
							<div class="grid grid-cols-2 gap-2">
								<div class="rounded-lg border border-gray-200 bg-gray-50/50 px-3 py-2">
									<p class="text-xs text-muted-foreground">Base de datos</p>
									<p class="font-medium text-foreground">{{ getFileSize(mailbox.appInfo.DatabaseSize) }}</p>
								</div>
								<div class="rounded-lg border border-gray-200 bg-gray-50/50 px-3 py-2">
									<p class="text-xs text-muted-foreground">Memoria</p>
									<p class="font-medium text-foreground">{{ getFileSize(mailbox.appInfo.RuntimeStats.Memory) }}</p>
								</div>
							</div>
						</div>
						<div class="rounded-lg border border-gray-200 bg-gray-50/50">
							<div class="flex items-center justify-between border-b border-gray-200 px-3 py-2">
								<h3 class="text-sm font-medium text-foreground">Estadísticas</h3>
								<Button variant="outline" size="sm" @click="loadInfo">Actualizar</Button>
							</div>
							<div class="px-3 py-2">
								<table class="w-full text-sm">
									<tbody class="text-muted-foreground">
										<tr>
											<td class="py-1">En ejecución desde</td>
											<td class="py-1 text-right text-foreground">{{ secondsToRelative(mailbox.appInfo.RuntimeStats.Uptime) }}</td>
										</tr>
										<tr>
											<td class="py-1">Messages deleted</td>
											<td class="py-1 text-right text-foreground">{{ formatNumber(mailbox.appInfo.RuntimeStats.MessagesDeleted) }}</td>
										</tr>
										<tr>
											<td class="py-1">SMTP accepted</td>
											<td class="py-1 text-right text-foreground">
												{{ formatNumber(mailbox.appInfo.RuntimeStats.SMTPAccepted) }}
												<small class="text-muted-foreground">({{ getFileSize(mailbox.appInfo.RuntimeStats.SMTPAcceptedSize) }})</small>
											</td>
										</tr>
										<tr>
											<td class="py-1">SMTP rejected</td>
											<td class="py-1 text-right text-foreground">{{ formatNumber(mailbox.appInfo.RuntimeStats.SMTPRejected) }}</td>
										</tr>
										<tr v-if="mailbox.uiConfig.DuplicatesIgnored">
											<td class="py-1">SMTP ignored</td>
											<td class="py-1 text-right text-foreground">{{ formatNumber(mailbox.appInfo.RuntimeStats.SMTPIgnored) }}</td>
										</tr>
									</tbody>
								</table>
							</div>
						</div>
					</div>
				</div>
				<DialogFooter class="border-t border-gray-200 pt-4">
					<Button variant="outline" @click="appInfoOpen = false">Cerrar</Button>
				</DialogFooter>
			</DialogContent>
		</Dialog>

		<Dialog v-model:open="enableNotificationsOpen">
			<DialogContent class="bg-white">
				<DialogHeader>
					<DialogTitle>Enable browser notifications?</DialogTitle>
					<DialogDescription>
						¿Recibir notificaciones del navegador cuando lleguen nuevos mensajes? El navegador pedirá
						confirmación. Debes tener mail.ers.lat abierto en una pestaña para recibirlas.
					</DialogDescription>
				</DialogHeader>
				<DialogFooter>
					<Button variant="outline" @click="enableNotificationsOpen = false">Cancel</Button>
					<Button @click="requestNotifications">Enable notifications</Button>
				</DialogFooter>
			</DialogContent>
		</Dialog>
	</template>

	<AjaxLoader :loading="loading" />
</template>

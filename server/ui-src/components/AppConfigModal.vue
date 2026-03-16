<script>
import CommonMixins from "../mixins/CommonMixins";
import { auth, setMe, clearAuth } from "../stores/auth";
import { mailbox } from "../stores/mailbox";
import { ui } from "../stores/ui";
import timezones from "timezones-list";
import axios from "axios";
import { Button } from "./ui/button";
import { Input } from "./ui/input";
import { Label } from "./ui/label";
import {
	Select,
	SelectContent,
	SelectItem,
	SelectTrigger,
	SelectValue,
} from "./ui/select";
import { Switch } from "./ui/switch";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "./ui/tabs";
import {
	Dialog,
	DialogContent,
	DialogHeader,
	DialogTitle,
	DialogFooter,
	DialogDescription,
} from "./ui/dialog";
import {
	User,
	Inbox,
	Users,
	Settings,
	Info,
	LogOut,
	Loader2,
	Copy,
	Check,
	Mail,
} from "lucide-vue-next";

export default {
	components: {
		Button,
		Input,
		Label,
		Select,
		SelectContent,
		SelectItem,
		SelectTrigger,
		SelectValue,
		Switch,
		Tabs,
		TabsContent,
		TabsList,
		TabsTrigger,
		Dialog,
		DialogContent,
		DialogHeader,
		DialogTitle,
		DialogFooter,
		DialogDescription,
		User,
		Inbox,
		Users,
		Settings,
		Info,
		LogOut,
		Loader2,
		Copy,
		Check,
		Mail,
	},
	mixins: [CommonMixins],
	emits: ["switch-mailbox"],
	data() {
		return {
			auth,
			mailbox,
			theme: localStorage.getItem("theme") || "light",
			timezones,
			chaosConfig: false,
			chaosUpdated: false,
			inviteEmail: "",
			members: [],
			inviteLoading: false,
			inviteError: "",
			copiedToken: false,
		};
	},
	computed: {
		configOpen: {
			get() {
				return !!ui.openModals.SettingsModal;
			},
			set(v) {
				ui.openModals.SettingsModal = v;
			},
		},
		resolve() {
			return (u) => this.$router.resolve(u).href;
		},
		tabList() {
			const list = [];
			if (auth.saasMode && auth.user) {
				list.push({ value: "buzones", label: "Buzones", icon: Inbox });
				list.push({ value: "configuracion", label: "Configuración", icon: Settings });
				list.push({ value: "cuenta", label: "Cuenta", icon: User });
			} else {
				list.push({ value: "configuracion", label: "Configuración", icon: Settings });
				list.push({ value: "about", label: "Acerca de", icon: Info });
			}
			return list;
		},
		defaultTab() {
			return auth.saasMode && auth.user ? "buzones" : "configuracion";
		},
	},
	watch: {
		theme(v) {
			if (v === "auto") localStorage.removeItem("theme");
			else localStorage.setItem("theme", v);
			this.setTheme();
		},
		chaosConfig: { handler() { this.chaosUpdated = true; }, deep: true },
		"mailbox.skipConfirmations"(v) {
			if (v) localStorage.setItem("skip-confirmations", "true");
			else localStorage.removeItem("skip-confirmations");
		},
	},
	mounted() {
		this.setTheme();
		mailbox.skipConfirmations = !!localStorage.getItem("skip-confirmations");
	},
	methods: {
		setTheme() {
			const root = document.documentElement;
			const isDark =
				this.theme === "dark" ||
				(this.theme === "auto" && window.matchMedia("(prefers-color-scheme: dark)").matches);
			if (isDark) root.classList.add("dark");
			else root.classList.remove("dark");
		},
		loadInfo() {
			this.get(this.resolve("/api/v1/info"), null, (response) => {
				mailbox.appInfo = response.data;
			});
		},
		loadChaos() {
			this.get(this.resolve("/api/v1/chaos"), null, (response) => {
				this.chaosConfig = response.data;
				this.$nextTick(() => { this.chaosUpdated = false; });
			});
		},
		saveChaos() {
			this.put(this.resolve("/api/v1/chaos"), this.chaosConfig, (response) => {
				this.chaosConfig = response.data;
				this.$nextTick(() => { this.chaosUpdated = false; });
			});
		},
		async switchMailbox(mb) {
			try {
				await axios.put(this.resolve("/api/v1/mailboxes/current"), { mailbox_id: mb.id });
				auth.mailbox = mb;
				this.$emit("switch-mailbox");
			} catch (e) {}
		},
		async logout() {
			try {
				await axios.post(this.resolve("/api/v1/auth/logout"));
				clearAuth();
				auth.loaded = true;
				this.configOpen = false;
				this.$router.replace("/");
			} catch (e) {
				clearAuth();
				auth.loaded = true;
				this.configOpen = false;
				this.$router.replace("/");
			}
		},
		async loadMembers() {
			if (!auth.mailbox) return;
			try {
				const { data } = await axios.get(this.resolve(`/api/v1/mailboxes/${auth.mailbox.id}/members`));
				this.members = data.members || [];
			} catch (e) {
				this.members = [];
			}
		},
		async inviteMember() {
			this.inviteError = "";
			if (!this.inviteEmail.trim()) return;
			this.inviteLoading = true;
			try {
				await axios.post(this.resolve(`/api/v1/mailboxes/${auth.mailbox.id}/members`), {
					email: this.inviteEmail.trim(),
				});
				this.inviteEmail = "";
				this.loadMembers();
			} catch (e) {
				this.inviteError = e.response?.status === 404 ? "No hay usuario con ese correo" : "Error al invitar";
			} finally {
				this.inviteLoading = false;
			}
		},
		async removeMember(userId) {
			try {
				await axios.delete(this.resolve(`/api/v1/mailboxes/${auth.mailbox.id}/members/${userId}`));
				this.loadMembers();
			} catch (e) {}
		},
		copyToken() {
			if (!auth.mailbox?.token) return;
			navigator.clipboard.writeText(auth.mailbox.token);
			this.copiedToken = true;
			setTimeout(() => { this.copiedToken = false; }, 2000);
		},
		onOpen() {
			if (auth.mailbox) this.loadMembers();
			if (mailbox.appInfo?.Version) return;
			this.loadInfo();
		},
	},
};
</script>

<template>
	<Dialog v-model:open="configOpen" @open-change="(v) => v && onOpen()">
		<DialogContent class="flex max-h-[90vh] max-w-2xl flex-col overflow-hidden bg-white font-apple">
			<DialogHeader class="pr-10 shrink-0">
				<DialogTitle class="text-lg font-semibold tracking-tight">Configuración</DialogTitle>
				<DialogDescription class="text-muted-foreground">
					Centro de configuración de tu cuenta y del buzón actual.
				</DialogDescription>
			</DialogHeader>
			<Tabs :default-value="defaultTab" class="flex min-h-0 flex-1 flex-col overflow-hidden">
				<TabsList class="grid w-full shrink-0 rounded-lg bg-gray-100 p-1" :class="tabList.length === 2 ? 'grid-cols-2' : 'grid-cols-3'">
					<TabsTrigger
						v-for="tab in tabList"
						:key="tab.value"
						:value="tab.value"
						class="gap-1.5 rounded-md text-xs font-medium transition-colors data-[state=active]:bg-white data-[state=active]:text-foreground data-[state=active]:shadow-sm sm:text-sm"
					>
						<component :is="tab.icon" class="h-3.5 w-3.5 shrink-0" />
						<span class="truncate">{{ tab.label }}</span>
					</TabsTrigger>
				</TabsList>
				<!-- Buzones: selector + token + invitaciones unificados -->
				<TabsContent value="buzones" class="mt-4 min-h-0 flex-1 overflow-y-auto data-[state=active]:flex data-[state=active]:flex-col">
					<div v-if="auth.saasMode && auth.user" class="space-y-6 pb-2">
						<div>
							<h3 class="text-sm font-medium text-foreground">Tus buzones</h3>
							<p class="mt-1 text-xs text-muted-foreground">Selecciona el buzón con el que quieres trabajar.</p>
							<div class="mt-2 flex flex-col gap-1">
								<button
									v-for="mb in auth.mailboxes"
									:key="mb.id"
									type="button"
									:class="[
										'flex items-center justify-between rounded-lg px-3 py-2.5 text-left text-sm transition-colors',
										auth.mailbox?.id === mb.id ? 'bg-gray-100 font-medium text-foreground' : 'hover:bg-gray-50 text-gray-700',
									]"
									@click="switchMailbox(mb)"
								>
									<span class="flex items-center gap-2 truncate">
										<Mail class="h-4 w-4 shrink-0 text-gray-500" />
										{{ mb.name }}
									</span>
									<span class="shrink-0 text-xs text-muted-foreground">{{ mb.role }}</span>
								</button>
							</div>
						</div>
						<div v-if="auth.mailbox" class="space-y-6 border-t border-gray-200 pt-6">
							<div>
								<h3 class="text-sm font-medium text-foreground">Token del buzón</h3>
								<p class="mt-1 text-xs text-muted-foreground">Usa este token para SMTP o la API.</p>
								<div class="mt-2 flex gap-2">
									<code class="min-w-0 flex-1 break-all rounded-lg bg-gray-100 px-3 py-2 text-xs font-mono text-gray-800">
										{{ auth.mailbox.token }}
									</code>
									<Button variant="outline" size="icon" class="h-9 w-9 shrink-0" title="Copiar" @click="copyToken">
										<Check v-if="copiedToken" class="h-4 w-4 text-green-600" />
										<Copy v-else class="h-4 w-4" />
									</Button>
								</div>
							</div>
							<div>
								<h3 class="text-sm font-medium text-foreground">Invitar a este buzón</h3>
								<div class="mt-2 flex gap-2">
									<Input
										id="invite-email"
										v-model="inviteEmail"
										type="email"
										placeholder="correo@ejemplo.com"
										class="h-9 min-w-0 flex-1"
										@keydown.enter.prevent="inviteMember"
									/>
									<Button class="h-9 shrink-0" :disabled="inviteLoading || !inviteEmail.trim()" @click="inviteMember">
										<Loader2 v-if="inviteLoading" class="h-4 w-4 animate-spin" />
										<span v-else>Invitar</span>
									</Button>
								</div>
								<p v-if="inviteError" class="mt-1 text-xs text-red-600">{{ inviteError }}</p>
								<p class="mt-3 text-xs text-muted-foreground">Miembros con acceso</p>
								<ul class="mt-1 max-h-36 divide-y divide-gray-100 overflow-y-auto rounded-lg bg-gray-50">
									<li
										v-for="m in members"
										:key="m.id"
										class="flex items-center justify-between px-3 py-2 text-sm"
									>
										<span class="min-w-0 truncate text-foreground">{{ m.email || m.user_id }}</span>
										<span class="flex shrink-0 items-center gap-2">
											<span class="text-xs text-muted-foreground">{{ m.role }}</span>
											<Button
												v-if="m.role === 'member'"
												variant="ghost"
												size="sm"
												class="h-7 px-2 text-red-600 hover:bg-red-50 hover:text-red-700"
												@click="removeMember(m.user_id)"
											>
												Quitar
											</Button>
										</span>
									</li>
								</ul>
							</div>
						</div>
					</div>
				</TabsContent>
				<!-- Cuenta: solo perfil y cerrar sesión -->
				<TabsContent value="cuenta" class="mt-4 min-h-0 flex-1 overflow-y-auto data-[state=active]:flex data-[state=active]:flex-col">
					<div v-if="auth.user" class="space-y-6 pb-2">
						<div class="rounded-lg bg-gray-50 p-4">
							<p class="text-sm font-medium text-foreground">{{ auth.user.name || auth.user.email }}</p>
							<p class="mt-1 text-sm text-muted-foreground">{{ auth.user.email }}</p>
						</div>
						<Button variant="outline" class="w-fit gap-2" @click="logout">
							<LogOut class="h-4 w-4" />
							Cerrar sesión
						</Button>
					</div>
				</TabsContent>
				<!-- Configuración: ajustes de la interfaz (estilo Google) -->
				<TabsContent value="configuracion" class="mt-4 min-h-0 flex-1 overflow-y-auto pb-2 data-[state=active]:flex data-[state=active]:flex-col">
					<div class="divide-y divide-gray-200">
						<div class="flex items-center justify-between gap-4 py-3 first:pt-0">
							<div class="min-w-0 flex-1">
								<Label for="theme" class="text-sm font-medium text-foreground">Tema</Label>
								<p class="text-xs text-muted-foreground mt-0.5">Aspecto general de la interfaz</p>
							</div>
							<Select v-model="theme">
								<SelectTrigger id="theme" class="h-9 w-[140px] shrink-0">
									<SelectValue />
								</SelectTrigger>
								<SelectContent>
									<SelectItem value="auto">Automático</SelectItem>
									<SelectItem value="light">Claro</SelectItem>
									<SelectItem value="dark">Oscuro</SelectItem>
								</SelectContent>
							</Select>
						</div>
						<div class="flex items-center justify-between gap-4 py-3">
							<div class="min-w-0 flex-1">
								<Label for="timezone" class="text-sm font-medium text-foreground">Zona horaria</Label>
								<p class="text-xs text-muted-foreground mt-0.5">Para búsquedas por fecha</p>
							</div>
							<select
								id="timezone"
								v-model="mailbox.timeZone"
								class="h-9 min-w-[160px] shrink-0 rounded-md border border-gray-200 bg-white px-3 py-1.5 text-sm text-foreground"
							>
								<option value="">Predeterminada</option>
								<option v-for="t in timezones" :key="t.tzCode" :value="t.tzCode">{{ t.label }}</option>
							</select>
						</div>
						<div class="flex items-center justify-between gap-4 py-3">
							<Label for="tagColors" class="flex-1 cursor-pointer text-sm font-medium text-foreground">Colores automáticos en etiquetas</Label>
							<Switch id="tagColors" class="shrink-0" :model-value="mailbox.showTagColors" @update:model-value="mailbox.showTagColors = $event" />
						</div>
						<div class="flex items-center justify-between gap-4 py-3">
							<Label for="htmlCheck" class="flex-1 cursor-pointer text-sm font-medium text-foreground">Pestaña de comprobación HTML</Label>
							<Switch id="htmlCheck" class="shrink-0" :model-value="mailbox.showHTMLCheck" @update:model-value="mailbox.showHTMLCheck = $event" />
						</div>
						<div class="flex items-center justify-between gap-4 py-3">
							<Label for="linkCheck" class="flex-1 cursor-pointer text-sm font-medium text-foreground">Pestaña de comprobación de enlaces</Label>
							<Switch id="linkCheck" class="shrink-0" :model-value="mailbox.showLinkCheck" @update:model-value="mailbox.showLinkCheck = $event" />
						</div>
						<div v-if="mailbox.uiConfig.SpamAssassin" class="flex items-center justify-between gap-4 py-3">
							<Label for="spamCheck" class="flex-1 cursor-pointer text-sm font-medium text-foreground">Pestaña de comprobación de spam</Label>
							<Switch id="spamCheck" class="shrink-0" :model-value="mailbox.showSpamCheck" @update:model-value="mailbox.showSpamCheck = $event" />
						</div>
						<div class="flex items-center justify-between gap-4 py-3">
							<div class="min-w-0 flex-1">
								<Label for="skip-confirmations" class="cursor-pointer text-sm font-medium text-foreground">Omitir confirmaciones</Label>
								<p class="text-xs text-muted-foreground mt-0.5">Marcar todo leído / borrar todo</p>
							</div>
							<Switch id="skip-confirmations" class="shrink-0" :model-value="!!mailbox.skipConfirmations" @update:model-value="mailbox.skipConfirmations = $event" />
						</div>
					</div>
					<template v-if="mailbox.uiConfig.MessageRelay?.Enabled">
						<div class="mt-6 space-y-2 border-t border-gray-200 pt-4">
							<Label class="text-sm font-medium">Direcciones por defecto (release)</Label>
							<p class="text-xs text-muted-foreground">Correos predeterminados al reenviar mensajes</p>
							<Input
								:model-value="(mailbox.defaultReleaseAddresses || []).join(', ')"
								placeholder="correo1@ejemplo.com, correo2@ejemplo.com"
								class="h-9"
								@update:model-value="mailbox.defaultReleaseAddresses = $event ? $event.split(/[,\s]+/).filter(Boolean) : []"
							/>
						</div>
					</template>
					<template v-if="mailbox.uiConfig.ChaosEnabled">
						<div class="mt-6 space-y-3 border-t border-gray-200 pt-4">
							<h3 class="text-sm font-medium">Chaos (fallos SMTP aleatorios)</h3>
							<Button variant="outline" size="sm" @click="loadChaos">Cargar configuración</Button>
							<template v-if="chaosConfig">
								<div class="grid gap-4 sm:grid-cols-2">
									<div class="space-y-2">
										<Label class="text-xs">Sender: código / probabilidad</Label>
										<div class="flex gap-2">
											<Input v-model.number="chaosConfig.Sender.ErrorCode" type="number" min="400" max="599" class="h-8" />
											<input v-model.number="chaosConfig.Sender.Probability" type="range" min="0" max="100" class="h-8 flex-1 accent-gray-700" />
										</div>
									</div>
									<div class="space-y-2">
										<Label class="text-xs">Recipient: código / probabilidad</Label>
										<div class="flex gap-2">
											<Input v-model.number="chaosConfig.Recipient.ErrorCode" type="number" min="400" max="599" class="h-8" />
											<input v-model.number="chaosConfig.Recipient.Probability" type="range" min="0" max="100" class="h-8 flex-1 accent-gray-700" />
										</div>
									</div>
								</div>
								<Button v-if="chaosUpdated" size="sm" @click="saveChaos">Guardar Chaos</Button>
							</template>
						</div>
					</template>
					<!-- Acerca de (dentro de Configuración cuando saas) -->
					<div v-if="auth.saasMode && auth.user" class="mt-6 border-t border-gray-200 pt-4">
						<h3 class="mb-3 text-sm font-medium text-foreground">Acerca de</h3>
						<div v-if="mailbox.appInfo?.Version" class="space-y-3">
							<p class="text-sm text-muted-foreground">
								<strong class="text-foreground">mail.ers.lat</strong>
								<code class="ml-1.5 rounded bg-gray-100 px-1.5 py-0.5 text-xs">v{{ mailbox.appInfo.Version }}</code>
							</p>
							<div class="flex flex-wrap gap-2">
								<Button variant="outline" size="sm" as="a" :href="resolve('/api/v1/')" target="_blank">API / Swagger</Button>
								<Button variant="outline" size="sm" as="a" href="https://github.com/axllent/mailpit" target="_blank">GitHub</Button>
							</div>
							<div v-if="mailbox.appInfo.RuntimeStats" class="grid gap-2 sm:grid-cols-2">
								<div class="rounded-lg bg-gray-50 px-3 py-2 text-sm">
									<p class="text-xs text-muted-foreground">Base de datos</p>
									<p class="font-medium text-foreground">{{ getFileSize(mailbox.appInfo.DatabaseSize) }}</p>
								</div>
								<div class="rounded-lg bg-gray-50 px-3 py-2 text-sm">
									<p class="text-xs text-muted-foreground">Memoria</p>
									<p class="font-medium text-foreground">{{ getFileSize(mailbox.appInfo.RuntimeStats.Memory) }}</p>
								</div>
							</div>
						</div>
						<p v-else class="text-sm text-muted-foreground">Cargando información…</p>
					</div>
				</TabsContent>
				<!-- About (solo cuando no saas) -->
				<TabsContent value="about" class="mt-4 min-h-0 flex-1 overflow-y-auto pb-2 data-[state=active]:flex data-[state=active]:flex-col">
					<div v-if="mailbox.appInfo?.Version" class="space-y-4">
						<p class="text-sm text-muted-foreground">
							<strong class="text-foreground">mail.ers.lat</strong>
							<code class="ml-1.5 rounded bg-gray-100 px-1.5 py-0.5 text-xs">v{{ mailbox.appInfo.Version }}</code>
						</p>
						<div class="flex flex-wrap gap-2">
							<Button variant="outline" size="sm" as="a" :href="resolve('/api/v1/')" target="_blank">API / Swagger</Button>
							<Button variant="outline" size="sm" as="a" href="https://github.com/axllent/mailpit" target="_blank">GitHub</Button>
						</div>
						<div v-if="mailbox.appInfo.RuntimeStats" class="grid gap-2 sm:grid-cols-2">
							<div class="rounded-lg bg-gray-50 px-3 py-2 text-sm">
								<p class="text-xs text-muted-foreground">Base de datos</p>
								<p class="font-medium text-foreground">{{ getFileSize(mailbox.appInfo.DatabaseSize) }}</p>
							</div>
							<div class="rounded-lg bg-gray-50 px-3 py-2 text-sm">
								<p class="text-xs text-muted-foreground">Memoria</p>
								<p class="font-medium text-foreground">{{ getFileSize(mailbox.appInfo.RuntimeStats.Memory) }}</p>
							</div>
						</div>
					</div>
					<p v-else class="text-sm text-muted-foreground">Cargando información…</p>
				</TabsContent>
			</Tabs>
			<DialogFooter class="mt-4 shrink-0 border-t border-gray-200 pt-4">
				<Button variant="outline" @click="configOpen = false">Cerrar</Button>
			</DialogFooter>
		</DialogContent>
	</Dialog>
</template>

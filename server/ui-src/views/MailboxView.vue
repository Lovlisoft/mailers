<script>
import About from "../components/AppAbout.vue";
import AjaxLoader from "../components/AjaxLoader.vue";
import AppConfigModal from "../components/AppConfigModal.vue";
import CommonMixins from "../mixins/CommonMixins";
import ListMessages from "../components/ListMessages.vue";
import LogoMailerslat from "../components/LogoMailerslat.vue";
import MessagesMixins from "../mixins/MessagesMixins";
import NavMailbox from "../components/NavMailbox.vue";
import NavSelected from "../components/NavSelected.vue";
import NavTags from "../components/NavTags.vue";
import Pagination from "../components/NavPagination.vue";
import SearchForm from "../components/SearchForm.vue";
import { Button } from "../components/ui/button";
import { Sheet, SheetContent, SheetTrigger } from "../components/ui/sheet";
import { auth } from "../stores/auth";
import { mailbox } from "../stores/mailbox";
import { pagination } from "../stores/pagination";
import { ui } from "../stores/ui";
import { Menu, Settings } from "lucide-vue-next";

export default {
	components: {
		About,
		AjaxLoader,
		AppConfigModal,
		ListMessages,
		LogoMailerslat,
		NavMailbox,
		NavSelected,
		NavTags,
		Pagination,
		SearchForm,
		Button,
		Sheet,
		SheetContent,
		SheetTrigger,
		Menu,
		Settings,
	},

	mixins: [CommonMixins, MessagesMixins],

	inject: ["eventBus"],

	data() {
		return {
			auth,
			mailbox,
			delayedRefresh: false,
			paginationDelayed: false,
		};
	},

	watch: {
		$route() {
			this.loadMailbox();
		},
	},

	mounted() {
		mailbox.searching = false;
		this.apiURI = this.resolve(`/api/v1/messages`);
		this.loadMailbox();

		this.eventBus.on("new", this.handleWSNew);
		this.eventBus.on("update", this.handleWSUpdate);
		this.eventBus.on("delete", this.handleWSDelete);
		this.eventBus.on("truncate", this.handleWSTruncate);
	},

	unmounted() {
		this.eventBus.off("new", this.handleWSNew);
		this.eventBus.off("update", this.handleWSUpdate);
		this.eventBus.off("delete", this.handleWSDelete);
		this.eventBus.off("truncate", this.handleWSTruncate);
	},

	computed: {
		sheetOpen: {
			get() {
				return ui.sheetOpen;
			},
			set(v) {
				ui.sheetOpen = v;
			},
		},
	},

	methods: {
		openConfig() {
			ui.openModals.SettingsModal = true;
		},

		loadMailbox() {
			const paginationParams = this.getPaginationParams();
			if (paginationParams?.start) {
				pagination.start = paginationParams.start;
			} else {
				pagination.start = 0;
			}
			if (paginationParams?.limit) {
				pagination.limit = paginationParams.limit;
			}
			this.loadMessages();
		},

		delayedPaginationUpdate() {
			if (this.paginationDelayed) return;
			this.paginationDelayed = true;
			window.setTimeout(() => {
				const path = this.$route.path;
				const p = { ...this.$route.query };
				if (pagination.start > 0) {
					p.start = pagination.start.toString();
				} else {
					delete p.start;
				}
				if (pagination.limit !== pagination.defaultLimit) {
					p.limit = pagination.limit.toString();
				} else {
					delete p.limit;
				}
				mailbox.autoPaginating = false;
				const params = new URLSearchParams(p);
				this.$router.replace(path + "?" + params.toString());
				this.paginationDelayed = false;
			}, 500);
		},

		handleWSNew(data) {
			if (pagination.start < 1) {
				mailbox.messages.unshift(data);
				if (mailbox.messages.length > pagination.limit) {
					mailbox.messages.pop();
				}
			} else {
				pagination.start++;
				this.delayedPaginationUpdate();
			}
		},

		handleWSUpdate(data) {
			for (let x = 0; x < this.mailbox.messages.length; x++) {
				if (this.mailbox.messages[x].ID === data.ID) {
					this.mailbox.messages[x] = { ...this.mailbox.messages[x], ...data };
					return;
				}
			}
		},

		handleWSDelete(data) {
			let removed = 0;
			for (let x = 0; x < this.mailbox.messages.length; x++) {
				if (this.mailbox.messages[x].ID === data.ID) {
					this.mailbox.messages.splice(x, 1);
					removed++;
					continue;
				}
			}
			if (!removed || this.delayedRefresh) return;
			this.delayedRefresh = true;
			window.setTimeout(() => {
				this.delayedRefresh = false;
				this.loadMessages();
			}, 500);
		},

		handleWSTruncate() {
			this.loadMessages();
		},

		reloadMailbox() {
			this.loadMessages();
		},
	},
};
</script>

<template>
	<div class="flex h-full min-h-0 flex-col">
		<!-- Barra superior fija: búsqueda + controles + logo pegado al borde inferior -->
		<header
			class="flex shrink-0 flex-row flex-wrap items-center gap-3 border-b border-border/80 bg-background/95 px-4 py-3 backdrop-blur supports-[backdrop-filter]:bg-background/60 md:gap-4"
		>
			<div class="flex w-full shrink-0 items-end md:w-auto md:max-w-[180px] lg:max-w-[200px]">
				<RouterLink
					to="/"
					class="block hover:opacity-90 transition-opacity"
					@click="reloadMailbox"
					aria-label="Ir al inicio"
				>
					<LogoMailerslat variant="header" />
				</RouterLink>
			</div>
			<div class="flex flex-1 min-w-0 justify-center md:max-w-2xl">
				<SearchForm />
			</div>
			<div class="flex flex-1 items-center justify-end gap-2 md:flex-1 md:justify-end md:gap-3">
				<NavSelected compact always-visible @load-messages="loadMessages" />
				<Pagination :total="mailbox.total" />
				<div class="block md:hidden">
					<Sheet v-model:open="sheetOpen">
						<SheetTrigger as-child>
							<Button variant="ghost" size="icon" class="h-9 w-9 hover:bg-muted">
								<Menu class="h-5 w-5" />
							</Button>
						</SheetTrigger>
						<SheetContent side="left" class="w-[280px] bg-background p-0">
							<div class="flex h-full flex-col overflow-y-auto p-4 font-apple">
								<NavMailbox @load-messages="loadMessages" />
								<NavTags />
								<div class="mt-auto pt-4 border-t border-border">
									<Button variant="ghost" class="w-full justify-start gap-2 text-muted-foreground" @click="openConfig(); sheetOpen = false">
										<Settings class="h-4 w-4" />
										Configuración
									</Button>
								</div>
							</div>
						</SheetContent>
					</Sheet>
				</div>
			</div>
		</header>

		<div class="flex min-h-0 flex-1 flex-row">
			<!-- Sidebar fija: navegación + configuración; bg sólido para tapar el borde izquierdo del logo -->
			<aside
				class="relative z-10 hidden w-[200px] shrink-0 flex-col border-r border-border/80 bg-background p-3 md:flex lg:w-[220px] font-apple"
			>
				<div class="flex flex-1 flex-col gap-0.5 overflow-y-auto">
					<NavMailbox @load-messages="loadMessages" />
					<NavTags />
				</div>
				<div class="mt-auto shrink-0 border-t border-border/60 pt-3">
					<Button
						variant="ghost"
						size="sm"
						class="w-full justify-start gap-2 text-muted-foreground hover:text-foreground hover:bg-muted/60"
						@click="openConfig"
					>
						<Settings class="h-4 w-4 shrink-0" />
						<span class="text-[13px] font-medium">Configuración</span>
					</Button>
				</div>
			</aside>

			<!-- Área principal: solo la lista de correos hace scroll -->
			<main class="flex min-h-0 flex-1 flex-col">
				<div class="flex shrink-0 items-center gap-2 border-b border-border/60 bg-background/50 px-3 py-2">
					<span v-if="mailbox.selected.length" class="text-sm text-muted-foreground">
						{{ mailbox.selected.length }} {{ mailbox.selected.length === 1 ? 'seleccionado' : 'seleccionados' }}
					</span>
				</div>
				<div class="min-h-0 flex-1 overflow-y-auto px-2 md:px-4">
					<ListMessages :loading-messages="loading" />
				</div>
			</main>
		</div>
	</div>

	<NavMailbox modals @load-messages="loadMessages" />
	<About modals />
	<AppConfigModal @switch-mailbox="loadMailbox" />
	<AjaxLoader :loading="loading" />
</template>

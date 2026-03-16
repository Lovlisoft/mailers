<script>
import AboutMailpit from "../components/AppAbout.vue";
import AjaxLoader from "../components/AjaxLoader.vue";
import AppConfigModal from "../components/AppConfigModal.vue";
import CommonMixins from "../mixins/CommonMixins";
import LogoMailerslat from "../components/LogoMailerslat.vue";
import NavMailbox from "../components/NavMailbox.vue";
import NavTags from "../components/NavTags.vue";
import Message from "../components/message/MessageItem.vue";
import Release from "../components/message/MessageRelease.vue";
import Screenshot from "../components/message/MessageScreenshot.vue";
import SearchForm from "../components/SearchForm.vue";
import { Button } from "../components/ui/button";
import {
	DropdownMenu,
	DropdownMenuContent,
	DropdownMenuItem,
	DropdownMenuLabel,
	DropdownMenuSeparator,
	DropdownMenuTrigger,
} from "../components/ui/dropdown-menu";
import { mailbox } from "../stores/mailbox";
import { pagination } from "../stores/pagination";
import { ui } from "../stores/ui";
import dayjs from "dayjs";
import relativeTime from "dayjs/plugin/relativeTime";
import { ArrowLeft, Eye, EyeOff, Send, Trash2, Download, ChevronLeft, ChevronRight, Paperclip, Settings } from "lucide-vue-next";

export default {
	components: {
		AboutMailpit,
		AjaxLoader,
		AppConfigModal,
		LogoMailerslat,
		NavMailbox,
		NavTags,
		Message,
		Screenshot,
		Release,
		SearchForm,
		Button,
		DropdownMenu,
		DropdownMenuContent,
		DropdownMenuItem,
		DropdownMenuLabel,
		DropdownMenuSeparator,
		DropdownMenuTrigger,
		ArrowLeft,
		Eye,
		EyeOff,
		Send,
		Trash2,
		Download,
		ChevronLeft,
		ChevronRight,
		Paperclip,
		Settings,
	},

	mixins: [CommonMixins],

	// global event bus to handle message status changes
	inject: ["eventBus"],

	data() {
		return {
			ui,
			mailbox,
			pagination,
			message: false,
			loadReleaseModal: false,
			errorMessage: false,
			apiSideNavURI: false,
			apiSideNavParams: URLSearchParams,
			apiIsMore: true,
			messagesList: [],
			liveLoaded: 0, // the number new messages prepended tp messageList
			scrollLoading: false,
			canLoadMore: true,
		};
	},

	computed: {
		// get current message read status
		isRead() {
			const l = this.messagesList.length;
			if (!this.message || !l) {
				return true;
			}

			for (let x = 0; x < l; x++) {
				if (this.messagesList[x].ID === this.message.ID) {
					return this.messagesList[x].Read;
				}
			}

			return true;
		},

		// get the previous message ID
		previousID() {
			const l = this.messagesList.length;
			if (!this.message || !l) {
				return false;
			}

			let id = false;
			for (let x = 0; x < l; x++) {
				if (this.messagesList[x].ID === this.message.ID) {
					return id;
				}
				id = this.messagesList[x].ID;
			}

			return false;
		},

		// get the next message ID
		nextID() {
			const l = this.messagesList.length;
			if (!this.message || !l) {
				return false;
			}

			let id = false;
			for (let x = l - 1; x > 0; x--) {
				if (this.messagesList[x].ID === this.message.ID) {
					return id;
				}
				id = this.messagesList[x].ID;
			}

			return id;
		},
	},

	watch: {
		$route() {
			this.loadMessage();
		},
	},

	created() {
		dayjs.extend(relativeTime);

		this.initLoadMoreAPIParams();
	},

	mounted() {
		this.loadMessage();

		this.messagesList = JSON.parse(JSON.stringify(this.mailbox.messages));
		if (!this.messagesList.length) {
			this.loadMore();
		}

		this.refreshUI();

		// subscribe to events
		this.eventBus.on("new", this.handleWSNew);
		this.eventBus.on("update", this.handleWSUpdate);
		this.eventBus.on("delete", this.handleWSDelete);
		this.eventBus.on("truncate", this.handleWSTruncate);
	},

	unmounted() {
		// unsubscribe from events
		this.eventBus.off("new", this.handleWSNew);
		this.eventBus.off("update", this.handleWSUpdate);
		this.eventBus.off("delete", this.handleWSDelete);
		this.eventBus.off("truncate", this.handleWSTruncate);
	},

	methods: {
		loadMessage() {
			this.message = false;
			const uri = this.resolve("/api/v1/message/" + this.$route.params.id);
			this.get(
				uri,
				false,
				(response) => {
					this.errorMessage = false;
					const d = response.data;

					// update read status in case websockets is not working
					this.handleWSUpdate({ ID: d.ID, Read: true });

					// replace inline images embedded as inline attachments
					if (d.HTML && d.Inline) {
						for (const i in d.Inline) {
							const a = d.Inline[i];
							if (a.ContentID !== "") {
								d.HTML = d.HTML.replace(
									new RegExp("(=[\"']?)(cid:" + a.ContentID + ")([\"|'|\\s|\\/|>|;])", "g"),
									"$1" + this.resolve("/api/v1/message/" + d.ID + "/part/" + a.PartID) + "$3",
								);
							}
							if (a.FileName.match(/^[a-zA-Z0-9_\-.]+$/)) {
								// some old email clients use the filename
								d.HTML = d.HTML.replace(
									new RegExp("(=[\"']?)(" + a.FileName + ")([\"|'|\\s|\\/|>|;])", "g"),
									"$1" + this.resolve("/api/v1/message/" + d.ID + "/part/" + a.PartID) + "$3",
								);
							}
						}
					}

					// replace inline images embedded as regular attachments
					if (d.HTML && d.Attachments) {
						for (const i in d.Attachments) {
							const a = d.Attachments[i];
							if (a.ContentID !== "") {
								d.HTML = d.HTML.replace(
									new RegExp("(=[\"']?)(cid:" + a.ContentID + ")([\"|'|\\s|\\/|>|;])", "g"),
									"$1" + this.resolve("/api/v1/message/" + d.ID + "/part/" + a.PartID) + "$3",
								);
							}
							if (a.FileName.match(/^[a-zA-Z0-9_\-.]+$/)) {
								// some old email clients use the filename
								d.HTML = d.HTML.replace(
									new RegExp("(=[\"']?)(" + a.FileName + ")([\"|'|\\s|\\/|>|;])", "g"),
									"$1" + this.resolve("/api/v1/message/" + d.ID + "/part/" + a.PartID) + "$3",
								);
							}
						}
					}

					this.message = d;

					this.$nextTick(() => {
						this.scrollSidebarToCurrent();
					});
				},
				(error) => {
					this.errorMessage = true;
					if (error.response && error.response.data) {
						if (error.response.data.Error) {
							this.errorMessage = error.response.data.Error;
						} else {
							this.errorMessage = error.response.data;
						}
					} else if (error.request) {
						// The request was made but no response was received
						this.errorMessage = "Error sending data to the server. Please refresh the page.";
					} else {
						// Something happened in setting up the request that triggered an Error
						this.errorMessage = error.message;
					}
				},
			);
		},

		// UI refresh ticker to adjust relative times
		refreshUI() {
			window.setTimeout(() => {
				this.$forceUpdate();
				this.refreshUI();
			}, 30000);
		},

		// handler for websocket new messages
		handleWSNew(data) {
			// do not add when searching or >= 100 new messages have been received
			if (this.mailbox.searching || this.liveLoaded >= 100) {
				return;
			}

			this.liveLoaded++;
			this.messagesList.unshift(data);
		},

		// handler for websocket message updates
		handleWSUpdate(data) {
			for (let x = 0; x < this.messagesList.length; x++) {
				if (this.messagesList[x].ID === data.ID) {
					// update message
					this.messagesList[x] = { ...this.messagesList[x], ...data };
					return;
				}
			}
		},

		// handler for websocket message deletion
		handleWSDelete(data) {
			for (let x = 0; x < this.messagesList.length; x++) {
				if (this.messagesList[x].ID === data.ID) {
					// remove message from the list
					this.messagesList.splice(x, 1);
					return;
				}
			}
		},

		// handler for websocket message truncation
		handleWSTruncate() {
			// all messages gone, go to inbox
			this.$router.push("/");
		},

		// return whether the sidebar is visible
		sidebarVisible() {
			return this.$refs.MessageList.offsetParent !== null;
		},

		// scroll sidenav to current message if found
		scrollSidebarToCurrent() {
			const cont = document.getElementById("MessageList");
			if (!cont) {
				return;
			}
			const c = cont.querySelector(".router-link-active");
			if (c) {
				const outer = cont.getBoundingClientRect();
				const li = c.getBoundingClientRect();
				if (outer.top > li.top || outer.bottom < li.bottom) {
					c.scrollIntoView({
						behavior: "smooth",
						block: "center",
						inline: "nearest",
					});
				}
			}
		},

		scrollHandler(e) {
			if (!this.canLoadMore || this.scrollLoading) {
				return;
			}

			const { scrollTop, offsetHeight, scrollHeight } = e.target;
			if (scrollTop + offsetHeight + 150 >= scrollHeight) {
				this.loadMore();
			}
		},

		loadMore() {
			if (this.messagesList.length) {
				// get last created timestamp
				const oldest = this.messagesList[this.messagesList.length - 1].Created;
				// if set append `before=<ts>`
				this.apiSideNavParams.set("before", oldest);
			}

			this.scrollLoading = true;

			this.get(
				this.apiSideNavURI,
				this.apiSideNavParams,
				(response) => {
					if (response.data.messages.length) {
						this.messagesList.push(...response.data.messages);
					} else {
						this.canLoadMore = false;
					}
					this.$nextTick(() => {
						this.scrollLoading = false;
					});
				},
				null,
				true,
			);
		},

		initLoadMoreAPIParams() {
			let apiURI = this.resolve(`/api/v1/messages`);
			const p = {};

			if (mailbox.searching) {
				apiURI = this.resolve(`/api/v1/search`);
				p.query = mailbox.searching;
			}

			if (pagination.limit !== pagination.defaultLimit) {
				p.limit = pagination.limit.toString();
			}

			this.apiSideNavURI = apiURI;

			this.apiSideNavParams = new URLSearchParams(p);
		},

		getRelativeCreated(message) {
			const d = new Date(message.Created);
			return dayjs(d).fromNow();
		},

		getPrimaryEmailTo(message) {
			if (message.To && message.To.length > 0) {
				return message.To[0].Address;
			}

			return "[ Undisclosed recipients ]";
		},

		isActive(id) {
			return this.message.ID === id;
		},

		toTagUrl(t) {
			if (t.match(/ /)) {
				t = `"${t}"`;
			}
			const p = {
				q: "tag:" + t,
			};
			if (pagination.limit !== pagination.defaultLimit) {
				p.limit = pagination.limit.toString();
			}
			const params = new URLSearchParams(p);
			return "/search?" + params.toString();
		},

		downloadMessageBody(str, ext) {
			const dl = document.createElement("a");
			dl.href = "data:text/plain," + encodeURIComponent(str);
			dl.target = "_blank";
			dl.download = this.message.ID + "." + ext;
			dl.click();
		},

		screenshotMessageHTML() {
			this.$refs.ScreenshotRef.initScreenshot();
		},

		// toggle current message read status
		toggleRead() {
			if (!this.message) {
				return false;
			}
			const read = !this.isRead;

			const ids = [this.message.ID];
			const uri = this.resolve("/api/v1/messages");
			this.put(uri, { Read: read, IDs: ids }, () => {
				if (!this.sidebarVisible()) {
					return this.goBack();
				}

				// manually update read status in case websockets is not working
				this.handleWSUpdate({ ID: this.message.ID, Read: read });
			});
		},

		deleteMessage() {
			const ids = [this.message.ID];
			const uri = this.resolve("/api/v1/messages");
			// calculate next ID before deletion to prevent WS race
			const goToID = this.nextID ? this.nextID : this.previousID;

			this.delete(uri, { IDs: ids }, () => {
				if (!this.sidebarVisible()) {
					return this.goBack();
				}
				if (goToID) {
					return this.$router.push("/view/" + goToID);
				}

				return this.goBack();
			});
		},

		// return to mailbox or search based on origin
		goBack() {
			mailbox.lastMessage = this.$route.params.id;

			if (mailbox.searching) {
				const p = {
					q: mailbox.searching,
				};
				if (pagination.start > 0) {
					p.start = pagination.start.toString();
				}
				if (pagination.limit !== pagination.defaultLimit) {
					p.limit = pagination.limit.toString();
				}
				this.$router.push("/search?" + new URLSearchParams(p).toString());
			} else {
				const p = {};
				if (pagination.start > 0) {
					p.start = pagination.start.toString();
				}
				if (pagination.limit !== pagination.defaultLimit) {
					p.limit = pagination.limit.toString();
				}
				if (p.start || p.limit) {
					this.$router.push("/?" + new URLSearchParams(p).toString());
				} else {
					this.$router.push("/");
				}
			}
		},

		reloadWindow() {
			location.reload();
		},

		initReleaseModal() {
			// reset releaseMessage to force re-render so default release addresses can be included
			this.loadReleaseModal = false;
			this.$nextTick(() => {
				this.loadReleaseModal = true;
				this.$nextTick(() => {
					this.modal("ReleaseModal").show();
					window.setTimeout(() => {
						// delay to allow elements to load / focus
						this.$refs.ReleaseRef.initTags();
					}, 250);
				});
			});
		},
	},
};
</script>

<template>
	<header
		class="flex shrink-0 flex-row flex-wrap items-center gap-3 border-b border-border/80 bg-background/95 px-4 py-3 backdrop-blur supports-[backdrop-filter]:bg-background/60 md:gap-4"
	>
		<div class="flex w-full shrink-0 items-end md:w-auto md:max-w-[180px] lg:max-w-[200px]">
			<RouterLink
				to="/"
				class="block hover:opacity-90 transition-opacity"
				@click="pagination.start = 0"
				aria-label="Ir al inicio"
			>
				<LogoMailerslat variant="header" />
			</RouterLink>
		</div>
		<div class="flex flex-1 min-w-0 justify-center md:max-w-2xl">
			<SearchForm />
		</div>
		<div class="flex items-center gap-2 md:gap-3">
			<RouterLink v-if="previousID" :to="'/view/' + previousID">
				<Button variant="ghost" size="icon" class="h-9 w-9 hover:bg-muted" title="Mensaje anterior">
					<ChevronLeft class="h-4 w-4" />
				</Button>
			</RouterLink>
			<Button v-else variant="ghost" size="icon" class="h-9 w-9 cursor-not-allowed opacity-40" disabled title="Mensaje anterior">
				<ChevronLeft class="h-4 w-4" />
			</Button>
			<RouterLink v-if="nextID" :to="'/view/' + nextID">
				<Button variant="ghost" size="icon" class="h-9 w-9 hover:bg-muted" title="Siguiente mensaje">
					<ChevronRight class="h-4 w-4" />
				</Button>
			</RouterLink>
			<Button v-else variant="ghost" size="icon" class="h-9 w-9 cursor-not-allowed opacity-40" disabled title="Siguiente mensaje">
				<ChevronRight class="h-4 w-4" />
			</Button>
			<Button variant="ghost" size="sm" class="hidden md:flex gap-1.5 hover:bg-muted" title="Configuración" @click="ui.openModals.SettingsModal = true">
				<Settings class="h-4 w-4" />
				<span class="text-[13px]">Config</span>
			</Button>
		</div>
	</header>

	<div class="flex min-h-0 flex-1 flex-row">
		<aside
			class="relative z-10 hidden w-full flex-col overflow-y-auto border-r border-border/80 bg-background p-3 md:flex md:max-w-[200px] lg:max-w-[220px] font-apple"
		>
			<NavMailbox />
			<NavTags />
			<div class="mt-auto shrink-0 border-t border-border/60 pt-3">
				<Button variant="ghost" size="sm" class="w-full justify-start gap-2 text-muted-foreground hover:text-foreground hover:bg-muted/60" @click="ui.openModals.SettingsModal = true">
					<Settings class="h-4 w-4 shrink-0" />
					<span class="text-[13px] font-medium">Configuración</span>
				</Button>
			</div>
		</aside>
		<aside
			id="MessageList"
			ref="MessageList"
			class="hidden w-full flex-col overflow-y-auto border-r border-border/80 bg-background p-3 xl:flex xl:max-w-[280px] font-apple"
		>
			<RouterLink
				to="/"
				class="mb-2 flex w-full items-center justify-between rounded-lg px-2.5 py-2 text-left text-[13px] font-medium text-foreground hover:bg-muted/60 transition-colors"
				@click="pagination.start = 0"
			>
				<span class="flex items-center gap-2">
					<ArrowLeft class="h-4 w-4 shrink-0" />
					{{ mailbox.searching ? "Búsqueda" : "Inbox" }}
				</span>
				<span v-if="mailbox.unread && !errorMessage" class="rounded-full bg-primary/15 px-2 py-0.5 text-[11px] font-medium text-primary">
					{{ formatNumber(mailbox.unread) }}
				</span>
			</RouterLink>
			<button
				v-if="liveLoaded >= 100"
				class="mb-2 w-full rounded-lg border border-amber-500/50 bg-amber-500/10 px-2.5 py-2 text-left text-[13px]"
				@click="reloadWindow()"
			>
				Recargar para ver mensajes nuevos
			</button>
			<div class="flex flex-1 flex-col gap-0.5 overflow-y-auto" @scroll="scrollHandler">
				<RouterLink
					v-for="summary in messagesList"
					:id="summary.ID"
					:key="'summary_' + summary.ID"
					:to="'/view/' + summary.ID"
					class="flex flex-col gap-1 rounded-md px-2 py-2 text-sm transition-colors hover:bg-muted"
					:class="[
						summary.Read ? 'opacity-70' : '',
						isActive(summary.ID) ? 'bg-muted font-medium' : '',
					]"
					@click="pagination.start = 0"
				>
					<div class="flex items-center justify-between gap-2">
						<span class="truncate font-medium">{{ summary.From?.Name || summary.From?.Address || "" }}</span>
						<span class="shrink-0 text-xs text-muted-foreground">
							<Paperclip v-if="summary.Attachments" class="inline h-3 w-3" />
							{{ getRelativeCreated(summary) }}
						</span>
					</div>
					<div class="truncate text-xs text-muted-foreground">
						To: {{ getPrimaryEmailTo(summary) }}
						<span v-if="summary.To && summary.To.length > 1">[+{{ summary.To.length - 1 }}]</span>
					</div>
					<div class="truncate font-medium">
						{{ summary.Subject !== "" ? summary.Subject : "[ no subject ]" }}
					</div>
					<div v-if="summary.Tags?.length" class="flex flex-wrap gap-1">
						<RouterLink
							v-for="t in summary.Tags"
							:key="t"
							:to="toTagUrl(t)"
							class="rounded px-1.5 py-0.5 text-xs font-medium"
							:style="
								mailbox.showTagColors
									? { backgroundColor: colorHash(t), color: '#fff' }
									: { backgroundColor: 'hsl(var(--muted))', color: 'hsl(var(--muted-foreground))' }
							"
							@click="pagination.start = 0"
						>
							{{ t }}
						</RouterLink>
					</div>
				</RouterLink>
			</div>
		</aside>

		<main class="min-h-0 flex-1 flex flex-col overflow-hidden">
			<div v-if="!errorMessage && message" class="flex shrink-0 flex-wrap items-center gap-1 border-b border-border/80 bg-muted/20 px-3 py-2">
				<Button variant="ghost" size="sm" class="h-8 gap-1.5 text-[13px]" title="Marcar como no leído" @click="toggleRead()">
					<EyeOff v-if="isRead" class="h-4 w-4" />
					<Eye v-else class="h-4 w-4" />
					{{ isRead ? "No leído" : "Leído" }}
				</Button>
				<Button
					v-if="mailbox.uiConfig.MessageRelay && mailbox.uiConfig.MessageRelay.Enabled"
					variant="ghost"
					size="sm"
					class="h-8 gap-1.5 text-[13px]"
					title="Enviar mensaje"
					@click="initReleaseModal()"
				>
					<Send class="h-4 w-4" />
					Enviar
				</Button>
				<Button variant="ghost" size="sm" class="h-8 gap-1.5 text-[13px] text-destructive hover:text-destructive" title="Eliminar" @click="deleteMessage()">
					<Trash2 class="h-4 w-4" />
					Eliminar
				</Button>
				<DropdownMenu>
					<DropdownMenuTrigger as-child>
						<Button variant="ghost" size="sm" class="h-8 gap-1.5 text-[13px]">
							<Download class="h-4 w-4" />
							Descargar
						</Button>
					</DropdownMenuTrigger>
					<DropdownMenuContent align="start" class="min-w-[200px]">
						<DropdownMenuItem as-child>
							<a :href="resolve('/api/v1/message/' + message.ID + '/raw?dl=1')" target="_blank">Mensaje raw</a>
						</DropdownMenuItem>
						<DropdownMenuItem v-if="message.HTML" @click="downloadMessageBody(message.HTML, 'html')">Cuerpo HTML</DropdownMenuItem>
						<DropdownMenuItem v-if="message.HTML" @click="screenshotMessageHTML()">Captura HTML</DropdownMenuItem>
						<DropdownMenuItem v-if="message.Text" @click="downloadMessageBody(message.Text, 'txt')">Cuerpo texto</DropdownMenuItem>
						<template v-if="message.Attachments && message.Attachments.length">
							<DropdownMenuSeparator />
							<DropdownMenuLabel>Adjuntos</DropdownMenuLabel>
							<DropdownMenuItem v-for="part in message.Attachments" :key="part.PartID" as-child>
								<RouterLink :to="'/api/v1/message/' + message.ID + '/part/' + part.PartID" target="_blank" class="flex items-center gap-2 min-w-[280px]">
									<Paperclip class="h-4 w-4 shrink-0" />
									<span class="truncate">{{ part.FileName || "[ sin nombre ]" }}</span>
									<span class="shrink-0 text-muted-foreground text-xs">{{ getFileSize(part.Size) }}</span>
								</RouterLink>
							</DropdownMenuItem>
						</template>
						<template v-if="message.Inline && message.Inline.length">
							<DropdownMenuSeparator />
							<DropdownMenuLabel>Imágenes inline</DropdownMenuLabel>
							<DropdownMenuItem v-for="part in message.Inline" :key="part.PartID" as-child>
								<RouterLink :to="'/api/v1/message/' + message.ID + '/part/' + part.PartID" target="_blank" class="flex items-center gap-2 min-w-[280px]">
									<Paperclip class="h-4 w-4 shrink-0" />
									<span class="truncate">{{ part.FileName || "[ sin nombre ]" }}</span>
									<span class="shrink-0 text-muted-foreground text-xs">{{ getFileSize(part.Size) }}</span>
								</RouterLink>
							</DropdownMenuItem>
						</template>
					</DropdownMenuContent>
				</DropdownMenu>
			</div>
			<div id="message-page" class="min-h-0 flex-1 overflow-y-auto p-4">
				<p v-if="errorMessage" class="py-12 text-center text-destructive">
					{{ errorMessage }}
				</p>
				<Message v-else-if="message" :key="message.ID" :message="message" />
			</div>
		</main>
	</div>

	<AppConfigModal @switch-mailbox="$router.push('/')" />
	<AboutMailpit modals />
	<AjaxLoader :loading="loading" />
	<Release
		v-if="mailbox.uiConfig.MessageRelay && loadReleaseModal"
		ref="ReleaseRef"
		:message="message"
		@delete="deleteMessage"
	/>
	<Screenshot v-if="message" ref="ScreenshotRef" :message="message" />
</template>

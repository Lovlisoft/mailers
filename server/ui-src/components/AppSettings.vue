<script>
import CommonMixins from "../mixins/CommonMixins";
import Tags from "bootstrap5-tags";
import timezones from "timezones-list";
import { mailbox } from "../stores/mailbox";
import { ui } from "../stores/ui";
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
import {
	Dialog,
	DialogContent,
	DialogFooter,
	DialogHeader,
	DialogTitle,
} from "./ui/dialog";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "./ui/tabs";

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
		Dialog,
		DialogContent,
		DialogFooter,
		DialogHeader,
		DialogTitle,
		Tabs,
		TabsContent,
		TabsList,
		TabsTrigger,
	},

	mixins: [CommonMixins],

	data() {
		return {
			mailbox,
			theme: localStorage.getItem("theme") || "light",
			timezones,
			chaosConfig: false,
			chaosUpdated: false,
			defaultReleaseAddressesOptions: localStorage.getItem("defaultReleaseAddresses")
				? JSON.parse(localStorage.getItem("defaultReleaseAddresses"))
				: [],
		};
	},

	computed: {
		settingsOpen: {
			get() {
				return !!ui.openModals.SettingsModal;
			},
			set(v) {
				ui.openModals.SettingsModal = v;
			},
		},
	},

	watch: {
		theme(v) {
			if (v === "auto") localStorage.removeItem("theme");
			else localStorage.setItem("theme", v);
			this.setTheme();
		},

		chaosConfig: {
			handler() {
				this.chaosUpdated = true;
			},
			deep: true,
		},

		"mailbox.skipConfirmations"(v) {
			if (v) localStorage.setItem("skip-confirmations", "true");
			else localStorage.removeItem("skip-confirmations");
		},
	},

		mounted() {
		this.setTheme();
		mailbox.skipConfirmations = !!localStorage.getItem("skip-confirmations");
		this.$nextTick(() => {
			try {
				Tags.init("select.tz");
				Tags.init("select.default-release-addresses");
			} catch (_) {}
		});
	},

	methods: {
		setTheme() {
			const root = document.documentElement;
			const isDark =
				this.theme === "dark" ||
				(this.theme === "auto" && window.matchMedia("(prefers-color-scheme: dark)").matches);
			if (isDark) {
				root.classList.add("dark");
			} else {
				root.classList.remove("dark");
			}
		},

		loadChaos() {
			this.get(this.resolve("/api/v1/chaos"), null, (response) => {
				this.chaosConfig = response.data;
				this.$nextTick(() => {
					this.chaosUpdated = false;
				});
			});
		},

		saveChaos() {
			this.put(this.resolve("/api/v1/chaos"), this.chaosConfig, (response) => {
				this.chaosConfig = response.data;
				this.$nextTick(() => {
					this.chaosUpdated = false;
				});
			});
		},
	},
};
</script>

<template>
	<Dialog v-model:open="settingsOpen">
		<DialogContent class="max-w-lg">
			<DialogHeader>
				<DialogTitle>Ajustes</DialogTitle>
			</DialogHeader>
			<Tabs default-value="ui" class="w-full">
				<TabsList class="grid w-full grid-cols-3">
					<TabsTrigger value="ui">Web UI</TabsTrigger>
					<TabsTrigger
						v-if="mailbox.uiConfig.MessageRelay?.Enabled"
						value="relay"
					>
						Message release
					</TabsTrigger>
					<TabsTrigger
						v-if="mailbox.uiConfig.ChaosEnabled"
						value="chaos"
						@click="loadChaos"
					>
						Chaos
					</TabsTrigger>
				</TabsList>
				<TabsContent value="ui" class="space-y-4 pt-4">
					<div class="space-y-2">
						<Label for="theme">Tema</Label>
						<Select v-model="theme">
							<SelectTrigger id="theme">
								<SelectValue />
							</SelectTrigger>
							<SelectContent>
								<SelectItem value="auto">Auto (detect from browser)</SelectItem>
								<SelectItem value="light">Light theme</SelectItem>
								<SelectItem value="dark">Dark theme</SelectItem>
							</SelectContent>
						</Select>
					</div>
					<div class="space-y-2">
						<Label for="timezone">Timezone (for date searches)</Label>
						<select
							id="timezone"
							v-model="mailbox.timeZone"
							class="flex h-9 w-full rounded-md border border-input bg-transparent px-3 py-1 text-sm"
						>
							<option value="">Select a timezone...</option>
							<option v-for="t in timezones" :key="t.tzCode" :value="t.tzCode">
								{{ t.label }}
							</option>
						</select>
					</div>
					<div class="flex items-center justify-between">
						<Label for="tagColors">Use auto-generated tag colors</Label>
						<Switch id="tagColors" :model-value="mailbox.showTagColors" @update:model-value="mailbox.showTagColors = $event" />
					</div>
					<div class="flex items-center justify-between">
						<Label for="htmlCheck">Show HTML check message tab</Label>
						<Switch id="htmlCheck" :model-value="mailbox.showHTMLCheck" @update:model-value="mailbox.showHTMLCheck = $event" />
					</div>
					<div class="flex items-center justify-between">
						<Label for="linkCheck">Show link check message tab</Label>
						<Switch id="linkCheck" :model-value="mailbox.showLinkCheck" @update:model-value="mailbox.showLinkCheck = $event" />
					</div>
					<div v-if="mailbox.uiConfig.SpamAssassin" class="flex items-center justify-between">
						<Label for="spamCheck">Show spam check message tab</Label>
						<Switch id="spamCheck" :model-value="mailbox.showSpamCheck" @update:model-value="mailbox.showSpamCheck = $event" />
					</div>
					<div class="flex items-center justify-between">
						<Label for="skip-confirmations" class="flex-1">
							Skip
							<template v-if="!mailbox.uiConfig.HideDeleteAllButton">
								<code>Delete all</code> &amp;
							</template>
							<code>Mark all read</code> confirmation dialogs
						</Label>
						<Switch id="skip-confirmations" :model-value="!!mailbox.skipConfirmations" @update:model-value="mailbox.skipConfirmations = $event" />
					</div>
				</TabsContent>
				<TabsContent v-if="mailbox.uiConfig.MessageRelay?.Enabled" value="relay" class="space-y-4 pt-4">
					<div class="space-y-2">
						<Label>Default release address(es)</Label>
						<p class="text-sm text-muted-foreground">
							Default "send to" addresses for the message release dialog. Comma-separated. Empty reverts
							to original recipients.
						</p>
						<Input
							:model-value="(mailbox.defaultReleaseAddresses || []).join(', ')"
							placeholder="Enter email addresses..."
							@update:model-value="
								mailbox.defaultReleaseAddresses = $event
									? $event.split(/[,\s]+/).filter(Boolean)
									: []
							"
						/>
					</div>
				</TabsContent>
				<TabsContent v-if="mailbox.uiConfig.ChaosEnabled" value="chaos" class="space-y-4 pt-4">
					<p class="text-sm text-muted-foreground">
						<b>Chaos</b> allows random SMTP failures for testing. See
						<a href="https://mailpit.axllent.org/docs/integration/chaos/" target="_blank" rel="noopener">
							documentation
						</a>.
					</p>
					<template v-if="chaosConfig">
						<div class="space-y-4">
							<div class="space-y-2">
								<Label>Trigger: Sender</Label>
								<div class="grid grid-cols-2 gap-4">
									<div>
										<Label class="text-xs">Response code</Label>
										<Input
											v-model.number="chaosConfig.Sender.ErrorCode"
											type="number"
											min="400"
											max="599"
										/>
									</div>
									<div>
										<Label class="text-xs">Probability ({{ chaosConfig.Sender.Probability }}%)</Label>
										<input
											v-model.number="chaosConfig.Sender.Probability"
											type="range"
											min="0"
											max="100"
											class="w-full"
										/>
									</div>
								</div>
							</div>
							<div class="space-y-2">
								<Label>Trigger: Recipient</Label>
								<div class="grid grid-cols-2 gap-4">
									<div>
										<Label class="text-xs">Response code</Label>
										<Input
											v-model.number="chaosConfig.Recipient.ErrorCode"
											type="number"
											min="400"
											max="599"
										/>
									</div>
									<div>
										<Label class="text-xs">Probability ({{ chaosConfig.Recipient.Probability }}%)</Label>
										<input
											v-model.number="chaosConfig.Recipient.Probability"
											type="range"
											min="0"
											max="100"
											class="w-full"
										/>
									</div>
								</div>
							</div>
							<div class="space-y-2">
								<Label>Trigger: Authentication</Label>
								<div class="grid grid-cols-2 gap-4">
									<div>
										<Label class="text-xs">Response code</Label>
										<Input
											v-model.number="chaosConfig.Authentication.ErrorCode"
											type="number"
											min="400"
											max="599"
										/>
									</div>
									<div>
										<Label class="text-xs">Probability ({{ chaosConfig.Authentication.Probability }}%)</Label>
										<input
											v-model.number="chaosConfig.Authentication.Probability"
											type="range"
											min="0"
											max="100"
											class="w-full"
										/>
									</div>
								</div>
							</div>
						</div>
						<Button v-if="chaosUpdated" class="w-full" @click="saveChaos">Update Chaos</Button>
					</template>
				</TabsContent>
			</Tabs>
			<DialogFooter>
				<Button variant="outline" @click="settingsOpen = false">Close</Button>
			</DialogFooter>
		</DialogContent>
	</Dialog>
</template>

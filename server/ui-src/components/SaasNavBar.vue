<script>
import { auth, setMe, clearAuth } from "../stores/auth";
import { Button } from "./ui/button";
import {
	DropdownMenu,
	DropdownMenuContent,
	DropdownMenuItem,
	DropdownMenuLabel,
	DropdownMenuSeparator,
	DropdownMenuTrigger,
} from "./ui/dropdown-menu";
import {
	Dialog,
	DialogContent,
	DialogHeader,
	DialogTitle,
	DialogFooter,
} from "./ui/dialog";
import { Input } from "./ui/input";
import { Label } from "./ui/label";
import { Mail, Users, LogOut, ChevronDown, Loader2 } from "lucide-vue-next";
import axios from "axios";

export default {
	components: {
		Button,
		DropdownMenu,
		DropdownMenuContent,
		DropdownMenuItem,
		DropdownMenuLabel,
		DropdownMenuSeparator,
		DropdownMenuTrigger,
		Dialog,
		DialogContent,
		DialogHeader,
		DialogTitle,
		DialogFooter,
		Input,
		Label,
		Mail,
		Users,
		LogOut,
		ChevronDown,
		Loader2,
	},
	data() {
		return {
			auth,
			manageOpen: false,
			inviteEmail: "",
			members: [],
			inviteLoading: false,
			inviteError: "",
		};
	},
	computed: {
		resolve() {
			return (u) => this.$router.resolve(u).href;
		},
	},
	methods: {
		async switchMailbox(mb) {
			try {
				await axios.put(this.resolve("/api/v1/mailboxes/current"), { mailbox_id: mb.id });
				auth.mailbox = mb;
				this.$emit("switch-mailbox");
			} catch (e) {
				// ignore
			}
		},
		async logout() {
			try {
				await axios.post(this.resolve("/api/v1/auth/logout"));
				clearAuth();
				auth.loaded = true;
				this.$router.replace("/");
			} catch (e) {
				clearAuth();
				auth.loaded = true;
				this.$router.replace("/");
			}
		},
		openManage() {
			this.manageOpen = true;
			this.inviteError = "";
			this.inviteEmail = "";
			if (auth.mailbox) this.loadMembers();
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
			} catch (e) {
				// ignore
			}
		},
	},
};
</script>

<template>
	<div class="flex items-center gap-2">
		<!-- Mailbox switcher -->
		<DropdownMenu v-if="auth.mailboxes.length">
			<DropdownMenuTrigger as-child>
				<Button variant="outline" size="sm" class="gap-1">
					<Mail class="h-4 w-4" />
					<span class="max-w-[120px] truncate">{{ auth.mailbox ? auth.mailbox.name : "Buzón" }}</span>
					<ChevronDown class="h-4 w-4" />
				</Button>
			</DropdownMenuTrigger>
			<DropdownMenuContent align="end" class="w-56">
				<DropdownMenuLabel>Cambiar buzón</DropdownMenuLabel>
				<DropdownMenuSeparator />
				<DropdownMenuItem
					v-for="mb in auth.mailboxes"
					:key="mb.id"
					@click="switchMailbox(mb)"
				>
					{{ mb.name }}
					<span class="ml-1 text-xs text-muted-foreground">({{ mb.role }})</span>
				</DropdownMenuItem>
			</DropdownMenuContent>
		</DropdownMenu>

		<!-- Manage members -->
		<Button variant="ghost" size="sm" title="Administrar invitaciones" @click="openManage">
			<Users class="h-4 w-4" />
		</Button>

		<!-- User menu -->
		<DropdownMenu>
			<DropdownMenuTrigger as-child>
				<Button variant="ghost" size="sm" class="gap-1">
					<span class="max-w-[140px] truncate text-sm">{{ auth.user?.email }}</span>
					<ChevronDown class="h-4 w-4" />
				</Button>
			</DropdownMenuTrigger>
			<DropdownMenuContent align="end">
				<DropdownMenuLabel>{{ auth.user?.name || auth.user?.email }}</DropdownMenuLabel>
				<DropdownMenuSeparator />
				<DropdownMenuItem @click="logout">
					<LogOut class="mr-2 h-4 w-4" />
					Cerrar sesión
				</DropdownMenuItem>
			</DropdownMenuContent>
		</DropdownMenu>
	</div>

	<!-- Manage members dialog -->
	<Dialog v-model:open="manageOpen">
		<DialogContent class="max-w-md">
			<DialogHeader>
				<DialogTitle>Invitaciones al buzón</DialogTitle>
			</DialogHeader>
			<div v-if="auth.mailbox" class="space-y-4">
				<div class="flex gap-2">
					<div class="flex-1">
						<Label for="invite-email">Invitar por correo</Label>
						<Input
							id="invite-email"
							v-model="inviteEmail"
							type="email"
							placeholder="correo@ejemplo.com"
							class="mt-1"
							@keydown.enter="inviteMember"
						/>
					</div>
					<Button class="mt-6" :disabled="inviteLoading || !inviteEmail.trim()" @click="inviteMember">
						<Loader2 v-if="inviteLoading" class="h-4 w-4 animate-spin" />
						<span v-else>Invitar</span>
					</Button>
				</div>
				<p v-if="inviteError" class="text-sm text-red-600">{{ inviteError }}</p>
				<div>
					<Label>Miembros</Label>
					<ul class="mt-1 max-h-48 space-y-1 overflow-y-auto rounded border p-2 text-sm">
						<li
							v-for="m in members"
							:key="m.id"
							class="flex items-center justify-between rounded px-2 py-1 hover:bg-muted/50"
						>
							<span>{{ m.email || m.user_id }}</span>
							<span class="text-muted-foreground">{{ m.role }}</span>
							<Button
								v-if="m.role === 'member'"
								variant="ghost"
								size="sm"
								class="h-7 text-destructive hover:text-destructive"
								@click="removeMember(m.user_id)"
							>
								Quitar
							</Button>
						</li>
					</ul>
				</div>
				<div v-if="auth.mailbox?.token" class="rounded bg-muted/50 p-2 text-xs">
					<strong>Token del buzón:</strong>
					<code class="block mt-1 break-all">{{ auth.mailbox.token }}</code>
					<span class="text-muted-foreground">Usa este token para que el correo llegue solo a este buzón.</span>
				</div>
			</div>
		</DialogContent>
	</Dialog>
</template>

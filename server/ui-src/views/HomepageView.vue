<script>
import CommonMixins from "../mixins/CommonMixins";
import LogoMailerslat from "../components/LogoMailerslat.vue";
import { auth, setMe, clearAuth } from "../stores/auth";
import { Button } from "../components/ui/button";
import { Input } from "../components/ui/input";
import { Label } from "../components/ui/label";
import { Mail, Lock, User, Loader2 } from "lucide-vue-next";
import axios from "axios";

export default {
	components: { Button, Input, Label, LogoMailerslat, Mail, Lock, User, Loader2 },
	mixins: [CommonMixins],
	data() {
		return {
			auth,
			mode: "login", // 'login' | 'register'
			email: "",
			password: "",
			name: "",
			error: "",
			loading: false,
		};
	},
	methods: {
		resolve(u) {
			return this.$router.resolve(u).href;
		},
		switchMode() {
			this.mode = this.mode === "login" ? "register" : "login";
			this.error = "";
		},
		async submitLogin() {
			this.error = "";
			this.loading = true;
			try {
				const { data } = await axios.post(this.resolve("/api/v1/auth/login"), {
					email: this.email.trim(),
					password: this.password,
				});
				setMe(data);
				this.$router.replace("/");
			} catch (e) {
				this.error = e.response?.status === 401 ? "Correo o contraseña incorrectos" : "Error al iniciar sesión";
			} finally {
				this.loading = false;
			}
		},
		async submitRegister() {
			this.error = "";
			if (!this.email.trim() || !this.password) {
				this.error = "Correo y contraseña son obligatorios";
				return;
			}
			this.loading = true;
			try {
				const { data } = await axios.post(this.resolve("/api/v1/auth/register"), {
					email: this.email.trim(),
					password: this.password,
					name: this.name.trim(),
				});
				setMe(data);
				this.$router.replace("/");
			} catch (e) {
				if (e.response?.status === 409) this.error = "Ese correo ya está registrado";
				else if (e.response?.status === 400) this.error = e.response?.data || "Datos inválidos";
				else this.error = "Error al crear la cuenta";
			} finally {
				this.loading = false;
			}
		},
		submit() {
			if (this.mode === "login") this.submitLogin();
			else this.submitRegister();
		},
	},
};
</script>

<template>
	<div class="min-h-screen flex flex-col bg-gradient-to-b from-slate-50 to-white">
		<header class="flex shrink-0 items-center justify-center border-b border-gray-200 bg-white px-4 py-4">
			<LogoMailerslat :size="40" :show-text="true" />
		</header>

		<main class="flex flex-1 flex-col items-center justify-center px-4 py-12">
			<div class="w-full max-w-md space-y-8">
				<div class="text-center">
					<h1 class="text-2xl font-bold text-gray-900">Testing de correo gratuito</h1>
					<p class="mt-2 text-gray-600">
						Crea una cuenta y obtén un buzón para capturar y revisar correos de prueba. Sin coste.
					</p>
				</div>

				<div class="rounded-xl border border-gray-200 bg-white p-6 shadow-sm">
					<div class="flex rounded-lg bg-gray-100 p-1">
						<button
							type="button"
							:class="[
								'flex-1 rounded-md py-2 text-sm font-medium transition-colors',
								mode === 'login' ? 'bg-white text-gray-900 shadow-sm' : 'text-gray-600 hover:text-gray-900',
							]"
							@click="mode = 'login'; error = ''"
						>
							Iniciar sesión
						</button>
						<button
							type="button"
							:class="[
								'flex-1 rounded-md py-2 text-sm font-medium transition-colors',
								mode === 'register' ? 'bg-white text-gray-900 shadow-sm' : 'text-gray-600 hover:text-gray-900',
							]"
							@click="mode = 'register'; error = ''"
						>
							Crear cuenta
						</button>
					</div>

					<form class="mt-6 space-y-4" @submit.prevent="submit">
						<div v-if="error" class="rounded-md bg-red-50 px-3 py-2 text-sm text-red-800">
							{{ error }}
						</div>
						<div>
							<Label for="email">Correo electrónico</Label>
							<div class="mt-1 flex rounded-md border border-gray-200 bg-white focus-within:border-gray-400 focus-within:ring-1 focus-within:ring-gray-300">
								<span class="inline-flex items-center pl-3 text-gray-400">
									<Mail class="h-4 w-4" />
								</span>
								<Input
									id="email"
									v-model="email"
									type="email"
									autocomplete="email"
									placeholder="tu@correo.com"
									class="border-0 focus-visible:ring-0 focus-visible:ring-offset-0"
								/>
							</div>
						</div>
						<div>
							<Label for="password">Contraseña</Label>
							<div class="mt-1 flex rounded-md border border-gray-200 bg-white focus-within:border-gray-400 focus-within:ring-1 focus-within:ring-gray-300">
								<span class="inline-flex items-center pl-3 text-gray-400">
									<Lock class="h-4 w-4" />
								</span>
								<Input
									id="password"
									v-model="password"
									type="password"
									autocomplete="password"
									:placeholder="mode === 'register' ? 'Mín. 6 caracteres' : ''"
									class="border-0 focus-visible:ring-0 focus-visible:ring-offset-0"
								/>
							</div>
						</div>
						<div v-if="mode === 'register'">
							<Label for="name">Nombre (opcional)</Label>
							<div class="mt-1 flex rounded-md border border-gray-200 bg-white focus-within:border-gray-400 focus-within:ring-1 focus-within:ring-gray-300">
								<span class="inline-flex items-center pl-3 text-gray-400">
									<User class="h-4 w-4" />
								</span>
								<Input
									id="name"
									v-model="name"
									type="text"
									autocomplete="name"
									placeholder="Tu nombre"
									class="border-0 focus-visible:ring-0 focus-visible:ring-offset-0"
								/>
							</div>
						</div>
						<Button type="submit" class="w-full" :disabled="loading">
							<Loader2 v-if="loading" class="mr-2 h-4 w-4 animate-spin" />
							{{ mode === "login" ? "Iniciar sesión" : "Crear cuenta" }}
						</Button>
					</form>
				</div>
			</div>
		</main>
	</div>
</template>

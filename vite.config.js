import path from "node:path";
import { fileURLToPath } from "node:url";
import { defineConfig } from "vite";
import tailwindcss from "@tailwindcss/vite";
import vue from "@vitejs/plugin-vue";

const __dirname = path.dirname(fileURLToPath(import.meta.url));

export default defineConfig({
	plugins: [vue(), tailwindcss()],
	server: {
		port: 8025,
		proxy: {
			"/api": {
				target: "http://localhost:8026",
				changeOrigin: true,
				ws: true,
				secure: false,
			},
			"/favicon.svg": { target: "http://localhost:8026" },
			"/favicon.ico": { target: "http://localhost:8026" },
			"/mailpit.svg": { target: "http://localhost:8026" },
			"/notification.png": { target: "http://localhost:8026" },
		},
	},
	resolve: {
		alias: {
			"@": path.resolve(__dirname, "./server/ui-src"),
		},
	},
	root: path.resolve(__dirname, "server/ui-src"),
	publicDir: "public",
	build: {
		outDir: path.resolve(__dirname, "server/ui/dist"),
		emptyOutDir: true,
		rollupOptions: {
			input: {
				app: path.resolve(__dirname, "server/ui-src/index.html"),
				docs: path.resolve(__dirname, "server/ui-src/docs.html"),
			},
			output: {
				entryFileNames: "[name].js",
				chunkFileNames: "assets/[name]-[hash].js",
				assetFileNames: (assetInfo) => {
					return assetInfo.name?.endsWith(".css") ? "app.css" : "assets/[name]-[hash][extname]";
				},
			},
		},
	},
});

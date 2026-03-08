import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';

export default defineConfig({
	plugins: [sveltekit()],
	server: {
		allowedHosts: ['archbox'],
		proxy: {
			'/api': {
				target: process.env.BACKEND_URL || 'http://backend:8080',
				changeOrigin: true
			}
		}
	}
});

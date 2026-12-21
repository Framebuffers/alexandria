import inertia from '@inertiajs/vite';
import tailwindcss from '@tailwindcss/vite';
import react from '@vitejs/plugin-react';
import laravel from 'laravel-vite-plugin';
import { defineConfig, lazyPlugins } from 'vite-plus';

export default defineConfig({
    lint: {
        ignorePatterns: ['public/**', 'bootstrap/ssr/**', 'storage/**'],
        options: { denyWarnings: true, typeAware: true, typeCheck: true },
    },
    fmt: {
        printWidth: 120,
        tabWidth: 4,
        singleQuote: true,
        ignorePatterns: ['**/*.md', 'cmd/alexandria/resources/views/**'],
    },
    plugins: lazyPlugins(() => [
        laravel({
            input: ['cmd/alexandria/resources/css/app.css', 'cmd/alexandria/resources/js/app.tsx'],
            refresh: false,
            detectTls: false,
        }),
        inertia(),
        react(),
        tailwindcss(),
    ]),
    server: {
        host: process.env.VITE_HOST ?? 'localhost',
        origin: process.env.VITE_ORIGIN,
        // The page is served from another port than Vite. Without this, the plugin allows only VITE_ORIGIN.
        cors: {
            origin: [
                /^https?:\/\/(localhost|127\.0\.0\.1)(:\d+)?$/,
                ...(process.env.APP_URL ? [process.env.APP_URL] : []),
            ],
        },
        watch: { ignored: ['**/storage/**'] },
    },
});

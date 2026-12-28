import inertia from '@inertiajs/vite';
import tailwindcss from '@tailwindcss/vite';
import vue from '@vitejs/plugin-vue';
import laravel from 'laravel-vite-plugin';
import { defineConfig, lazyPlugins } from 'vite-plus';

export default defineConfig({
    plugins: lazyPlugins(() => [
        laravel({
            input: ['resources/css/app.css', 'resources/js/app.ts'],
            refresh: false,
        }),
        inertia(),
        tailwindcss(),
        vue(),
    ]),
    // The security header does not allow files that are written inside other files.
    build: { assetsInlineLimit: 0 },
    lint: {
        ignorePatterns: ['public/**', 'resources/js/components/ui/**'],
        options: { denyWarnings: true, typeAware: true },
    },
    fmt: {
        printWidth: 180,
        tabWidth: 4,
        singleQuote: true,
        ignorePatterns: ['**/*.md', '**/*.json', '**/*.yml', '**/*.yaml', 'public/**', 'resources/views/**', 'resources/js/components/ui/**'],
    },
});

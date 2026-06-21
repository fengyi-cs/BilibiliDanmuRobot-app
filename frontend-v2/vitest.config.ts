import { defineConfig } from 'vitest/config';

export default defineConfig({
    test: {
        // Unit tests live next to source under src/. The e2e/ directory is
        // Playwright-only and must not be collected by vitest.
        include: ['src/**/*.{test,spec}.ts'],
        exclude: ['e2e/**', 'node_modules/**', 'dist/**'],
        environment: 'node',
    },
});

import '../css/app.css';
import { createInertiaApp } from '@inertiajs/svelte';
import { mount } from 'svelte';

void createInertiaApp({
    progress: {
        color: '#F53003',
    },
    resolve: (name) => {
        const pages = import.meta.glob('./pages/**/*.svelte', { eager: true });
        const page = pages[`./pages/${name}.svelte`] as any;
        if (!page) {
            throw new Error(`Inertia page not found: ${name}`);
        }
        return page;
    },
    setup({ el, App, props }) {
        if (!el) {
            throw new Error('Inertia root element was not found.');
        }
        try {
            mount(App as any, { target: el, props: props as any });
        } catch (error) {
            console.error('Inertia/Svelte mount failed:', error);
            const message = error instanceof Error ? (error.stack ?? error.message) : String(error);
            el.innerHTML = `<pre style="padding:16px;margin:16px;border:1px solid #d4351c;border-radius:8px;white-space:pre-wrap;color:#b00020;background:#fff">${message}</pre>`;
            throw error;
        }
    },
}).catch((error) => {
    console.error('Inertia app bootstrap failed:', error);
});

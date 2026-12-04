import '../css/app.css';

import { createInertiaApp } from '@inertiajs/vue3';
import { createApp, h, type DefineComponent } from 'vue';

void createInertiaApp({
    resolve: async (name) => {
        const pages = import.meta.glob<DefineComponent>('./pages/**/*.vue');
        const loader = pages[`./pages/${name}.vue`];
        if (!loader) {
            throw new Error(`Page not found: ./pages/${name}.vue`);
        }
        return await loader();
    },
    setup({ el, App, props, plugin }) {
        createApp({ render: () => h(App, props) })
            .use(plugin)
            .mount(el);
    },
    progress: {
        color: '#D94E34',
    },
});

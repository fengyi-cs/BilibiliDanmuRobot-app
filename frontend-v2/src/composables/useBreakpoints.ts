import { computed } from 'vue';
import { useBreakpoints as useVueUseBreakpoints } from '@vueuse/core';

const breakpoints = useVueUseBreakpoints({
    mobile: 480,
    tablet: 768,
    desktop: 1024,
});

export function useBreakpoints() {
    const isMobile = breakpoints.smallerOrEqual('mobile');
    const isTablet = breakpoints.between('mobile', 'desktop');
    const isDesktop = breakpoints.greaterOrEqual('desktop');

    const sidebarCollapsed = computed(() => isMobile.value);

    return {
        isMobile,
        isTablet,
        isDesktop,
        sidebarCollapsed,
    };
}

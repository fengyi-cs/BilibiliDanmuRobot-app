import { useBreakpoints } from './useBreakpoints';

export function useResponsive() {
    const { isMobile, isTablet, isDesktop } = useBreakpoints();

    return {
        isMobile,
        isTablet,
        isDesktop,
    };
}

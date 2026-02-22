import { computed } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useI18n } from 'vue-i18n';

export interface BreadcrumbItem {
    label: string;
    path: string;
    isActive: boolean;
}

function translateBreadcrumbKey(t: (key: string) => string, metaKey: string): string {
    switch (metaKey) {
        case 'views.login.title':
            return t('views.login.title');
        case 'layout.home':
            return t('layout.home');
        case 'views.dashboard.title':
            return t('views.dashboard.title');
        case 'views.instances.title':
            return t('views.instances.title');
        case 'views.instances.new':
            return t('views.instances.new');
        case 'views.instances.detail':
            return t('views.instances.detail');
        case 'views.botAccounts.title':
            return t('views.botAccounts.title');
        case 'views.alerts.title':
            return t('views.alerts.title');
        case 'views.logs.title':
            return t('views.logs.title');
        case 'views.system.title':
            return t('views.system.title');
        case 'views.settings.title':
            return t('views.settings.title');
        default:
            return metaKey;
    }
}

export function useBreadcrumb() {
    const route = useRoute();
    const router = useRouter();
    const { t } = useI18n();

    const breadcrumbs = computed<BreadcrumbItem[]>(() => {
        const matched = route.matched;
        const items: BreadcrumbItem[] = [];

        matched
            .filter(record => record.meta?.breadcrumb)
            .forEach((record, index, arr) => {
                const isLast = index === arr.length - 1;
                const currentPath = isLast ? route.path : (record.path || '/');

                items.push({
                    label: translateBreadcrumbKey(t, record.meta.breadcrumb as string),
                    path: currentPath,
                    isActive: isLast
                });

                if (isLast && record.path.includes(':')) {
                    const pathSegments = currentPath.split('/').filter(Boolean);
                    
                    if (pathSegments.length >= 2) {
                        const parentPath = '/' + pathSegments.slice(0, -1).join('/');
                        const parentRoute = router.getRoutes().find(r => r.path === parentPath);
                        
                        if (parentRoute && parentRoute.meta?.breadcrumb) {
                            items.splice(items.length - 1, 0, {
                                label: translateBreadcrumbKey(t, parentRoute.meta.breadcrumb as string),
                                path: parentPath,
                                isActive: false
                            });
                        }
                    }
                }
            });

        return items;
    });

    return {
        breadcrumbs,
    };
}

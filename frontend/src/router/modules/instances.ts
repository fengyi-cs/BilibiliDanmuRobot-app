const Layout = () => import("@/layout/index.vue");
const isWebMode = import.meta.env.VITE_WEB_MODE === "true";

export default {
  path: "/instances",
  name: "Instances",
  component: Layout,
  redirect: "/instances/list",
  meta: {
    icon: "list",
    title: "实例管理",
    showLink: isWebMode,
    rank: 1
  },
  children: [
    {
      path: "/instances/list",
      name: "InstancesList",
      component: () => import("@/views/instances/index.vue"),
      meta: {
        title: "实例列表",
        showLink: isWebMode
      }
    },
    {
      path: "/instances/:roomId",
      name: "InstanceDetail",
      component: () => import("@/views/instances/detail.vue"),
      meta: {
        title: "实例详情",
        showLink: false
      }
    },
    {
      path: "/instances/default",
      name: "DefaultConfig",
      component: () => import("@/views/instances/defaultConfig.vue"),
      meta: {
        title: "默认配置历史",
        showLink: isWebMode
      }
    }
  ]
} as RouteConfigsTable;

<script setup lang="ts">
// import { useI18n } from "vue-i18n";
import Motion from "../utils/motion";
import ReQrcode from "@/components/ReQrcode";
import { onMounted, reactive } from "vue";
import router from "@/router";
import { isWebMode } from "@/utils/webMode";
import { getControlToken, setControlToken } from "@/utils/controlToken";
// const { t } = useI18n();
const data = reactive({
  qrcode: "",
  islogin: false,
  loginfailed: false,
  token: getControlToken()
});

let wailsApp: any;
async function getWailsApp() {
  if (!wailsApp) {
    wailsApp = await import("../../../../wailsjs/go/main/App");
  }
  return wailsApp;
}

onMounted(() => {
  if (isWebMode) {
    data.islogin = !!data.token;
    return;
  }
  getqrcode();
  const id = setInterval(() => {
    checkLogin();
    if (data.islogin) {
      clearInterval(id);
    }
  }, 5000);
});

async function checkLogin() {
  const app = await getWailsApp();
  app.Getlogin().then(res => {
    switch (res) {
      case 1:
        data.islogin = true;
        window.localStorage.setItem("userInfo", "true");
        router.push("/welcome");
        return;
      case 3:
        getqrcode();
    }
  });
}

async function getqrcode() {
  const app = await getWailsApp();
  await app.GetloginStatus().then(res => {
    data.islogin = res;
  });
  if (data.islogin) {
    window.localStorage.setItem("userInfo", "true");
    router.push("/welcome");
  }
  app.Userlogin().then(result => {
    data.qrcode = result.data.url;
  });
}

function saveToken() {
  if (!data.token) {
    data.loginfailed = true;
    return;
  }
  setControlToken(data.token);
  window.localStorage.setItem("userInfo", "true");
  router.push("/instances/list");
}
</script>

<template>
  <template v-if="isWebMode">
    <Motion class="-mt-2 -mb-2">
      <el-text>
        <p class="text-gray-500 text-s" style="white-space: pre-wrap;">
          请输入 BDR_API_TOKEN 以访问控制台
        </p>
      </el-text>
    </Motion>
    <Motion :delay="150">
      <el-input v-model="data.token" placeholder="BDR_API_TOKEN" />
    </Motion>
    <Motion :delay="150" v-if="data.loginfailed">
      <el-text>
        <p class="text-red-500 text-s" style="white-space: pre-wrap;">Token 不能为空</p>
      </el-text>
    </Motion>
    <Motion :delay="150">
      <el-button class="w-full mt-4" @click="saveToken">进入控制台</el-button>
    </Motion>
  </template>
  <template v-else>
    <Motion class="-mt-2 -mb-2"> <ReQrcode :text=data.qrcode /> </Motion>
    <Motion :delay="200" v-if="data.loginfailed">
      <el-text>
        <p class="text-red-500 text-s" style="white-space: pre-wrap;">登录失败请重新扫码</p>
      </el-text>
    </Motion>
    <Motion :delay="200">
      <el-divider>
        <p class="text-gray-500 text-xs" style="white-space: pre-wrap;">哔哩哔哩APP<br>扫码登录</p>
      </el-divider>
    </Motion>
    <Motion :delay="150">
      <el-text>
        <p class="text-red-500 text-m" style="white-space: pre-wrap;">本项目永久免费!!!!</p>
      </el-text>
    </Motion>
    <Motion :delay="150">
      <el-button class="w-full mt-4" @click="getqrcode">
        点击刷新验证码
      </el-button>
    </Motion>
  </template>
</template>

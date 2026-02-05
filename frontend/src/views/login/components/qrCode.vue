<script setup lang="ts">
// import { useI18n } from "vue-i18n";
import Motion from "../utils/motion";
import ReQrcode from "@/components/ReQrcode";
import { onMounted, reactive } from "vue";
import router from "@/router";
import { isWebMode } from "@/utils/webMode";
import { clearControlToken, getControlToken, setControlToken } from "@/utils/controlToken";
// const { t } = useI18n();
const data = reactive({
  qrcode: "",
  islogin: false,
  loginfailed: false,
  loginError: "",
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
    // If token already exists and we previously marked logged-in, go directly to console.
    if (data.token && window.localStorage.getItem("userInfo") === "true") {
      router.push("/instances/list");
    }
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

async function saveToken() {
  data.loginfailed = false;
  data.loginError = "";

  if (!data.token) {
    data.loginfailed = true;
    data.loginError = "Token 不能为空";
    return;
  }

  const token = data.token.trim();
  setControlToken(token);

  // Validate token against an auth-protected endpoint.
  // If server doesn't enforce token (BDR_API_TOKEN empty), this will still pass.
  try {
    const resp = await fetch("/api/instances", {
      headers: {
        "X-Auth-Token": token
      }
    });
    if (resp.status === 401 || resp.status === 403) {
      clearControlToken();
      window.localStorage.removeItem("userInfo");
      data.loginfailed = true;
      data.loginError =
        "Token 无效：请填写服务端 BDR_API_TOKEN 的值（例如 docker-compose.yml 里的 change-me）";
      return;
    }
    if (!resp.ok) {
      data.loginfailed = true;
      data.loginError = `服务端返回异常: HTTP ${resp.status}`;
      return;
    }
  } catch (e: any) {
    data.loginfailed = true;
    data.loginError = e?.message || "无法连接控制面 API";
    return;
  }

  window.localStorage.setItem("userInfo", "true");
  router.push("/instances/list");
}
</script>

<template>
  <template v-if="isWebMode">
    <Motion class="-mt-2 -mb-2">
      <el-text>
        <p class="text-gray-500 text-s" style="white-space: pre-wrap;">
          请输入 BDR_API_TOKEN（服务端配置的 token 值）以访问控制台
        </p>
      </el-text>
    </Motion>
    <Motion :delay="150">
      <el-input v-model="data.token" placeholder="BDR_API_TOKEN" />
    </Motion>
    <Motion :delay="150" v-if="data.loginfailed">
      <el-text>
        <p class="text-red-500 text-s" style="white-space: pre-wrap;">{{ data.loginError || "登录失败" }}</p>
      </el-text>
    </Motion>
    <Motion :delay="150">
      <el-button class="w-full mt-4" @click="saveToken">进入控制台</el-button>
    </Motion>
    <Motion :delay="150" class="mt-4">
      <el-text>
        <p class="text-gray-500 text-xs" style="white-space: pre-wrap;">
          提示：Web 控制台仅用于实例/配置管理。机器人账号（B 站登录态）需要在服务端的
          &lt;BDR_DATA_DIR&gt;/token/ 下准备 bili_token.txt / bili_token.json。
        </p>
      </el-text>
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

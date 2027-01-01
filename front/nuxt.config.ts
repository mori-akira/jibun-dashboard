import tailwindcss from "@tailwindcss/vite";
import urlJoin from "url-join";

// https://nuxt.com/docs/api/configuration/nuxt-config
export default defineNuxtConfig({
  compatibilityDate: "2025-01-01",
  srcDir: ".",
  devtools: { enabled: false },
  ssr: false,
  css: ["~/assets/css/main.css"],
  modules: [
    "@nuxt/eslint",
    "@nuxt/ui",
    "@nuxt/icon",
    "@nuxtjs/i18n",
    [
      "@vee-validate/nuxt",
      {
        // disable or enable auto imports
        autoImports: true,
        // Use different names for components
        componentNames: {
          Form: "VeeForm",
          Field: "VeeField",
          FieldArray: "VeeFieldArray",
          ErrorMessage: "VeeErrorMessage",
        },
        // zod はフォームの検証には使わないため、連携パッケージを探させない
        typedSchemaPackage: "none",
      },
    ],
    "nuxt-codemirror",
    // nuxt-codemirror が自動インポートに存在しない .ts を指定しているため、拡張子を外して .js を参照させる
    (_options, nuxt) => {
      nuxt.hook("imports:extend", (imports) => {
        for (const item of imports) {
          if (item.name === "useNuxtCodeMirror") {
            item.from = item.from.replace(/\.ts$/, "");
          }
        }
      });
    },
    "@vite-pwa/nuxt",
  ],
  i18n: {
    strategy: "prefix_except_default",
    defaultLocale: "en",
    locales: [{ code: "en", name: "English" }],
    detectBrowserLanguage: {
      useCookie: true,
      cookieKey: "i18n_redirected",
      redirectOn: "root",
    },
    vueI18n: "i18n.config.ts",
  },
  runtimeConfig: {
    public: {
      baseUrl: process.env.NUXT_PUBLIC_BASE_URL || "/",
      apiBaseUrl: process.env.NUXT_PUBLIC_API_BASE_URL || "/",
      apiMode: process.env.NUXT_PUBLIC_API_MODE || "default",
      requireAuth: process.env.NUXT_PUBLIC_REQUIRE_AUTH || "off",
      region: process.env.NUXT_PUBLIC_REGION || "",
      cognitoClientId: process.env.NUXT_PUBLIC_COGNITO_CLIENT_ID || "",
      vapidPublicKey: process.env.NUXT_PUBLIC_VAPID_PUBLIC_KEY || "",
      cognitoDomain: process.env.NUXT_PUBLIC_COGNITO_DOMAIN || "",
      cognitoUserPoolId: process.env.NUXT_PUBLIC_COGNITO_USER_POOL_ID || "",
    },
  },
  app: {
    baseURL: process.env.NUXT_PUBLIC_BASE_URL || "/",
    head: {
      title: "Jibun Dashboard",
      viewport: "width=device-width",
      link: [
        {
          rel: "icon",
          type: "image/x-icon",
          href: urlJoin(process.env.NUXT_PUBLIC_BASE_URL || "/", "favicon.ico"),
        },
      ],
    },
  },
  build: {
    transpile: ["@vuepic/vue-datepicker"],
  },
  nuxtCodemirror: {
    basicSetup: true,
  },
  vite: {
    plugins: [
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      tailwindcss() as any,
      {
        name: "vite-plugin-ignore-sourcemap-warnings",
        apply: "build",
        configResolved(config) {
          config.build.rollupOptions.onwarn = (warning, warn) => {
            if (
              warning.code === "SOURCEMAP_BROKEN" &&
              warning.plugin === "@tailwindcss/vite:generate:build"
            ) {
              return;
            }

            warn(warning);
          };
        },
      },
    ],
    server: {
      watch: {
        usePolling: true,
      },
    },
  },
  pwa: {
    registerType: "autoUpdate",
    manifest: {
      name: "Jibun Dashboard",
      short_name: "Jibun",
      start_url: (process.env.NUXT_PUBLIC_BASE_URL || "/") + "",
      scope: (process.env.NUXT_PUBLIC_BASE_URL || "/") + "",
      display: "standalone",
      theme_color: "#111827",
      background_color: "#eeffff",
      icons: [
        {
          src: urlJoin(
            process.env.NUXT_PUBLIC_BASE_URL || "/",
            "icons/icon-192.png",
          ),
          sizes: "192x192",
          type: "image/png",
        },
        {
          src: urlJoin(
            process.env.NUXT_PUBLIC_BASE_URL || "/",
            "icons/icon-512.png",
          ),
          sizes: "512x512",
          type: "image/png",
        },
      ],
    },
    strategies: "buildSW",
    buildSW: {
      swSrc: "service-worker/sw.js",
      // S3 は拡張子なしの /200 と /404 を返せず、事前キャッシュ全体が失敗するため除く。
      // push-sw.js は sw.js の一部として読み込むため、キャッシュは要らない
      globIgnores: ["200.html", "404.html", "push-sw.js"],
    },
  },
});

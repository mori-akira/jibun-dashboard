// 本番の Service Worker。画面のファイルをキャッシュし、プッシュ通知を処理する。
// 使っている端末は /sw.js を登録しているため、ファイル名を変えないこと。
/* global importScripts */
import { clientsClaim } from "@vite-pwa/workbox-swkit/core";
import {
  createHandlerBoundToURL,
  precacheAndRoute,
} from "@vite-pwa/workbox-swkit/precaching";
import {
  NavigationRoute,
  registerRoute,
} from "@vite-pwa/workbox-swkit/routing";

importScripts("push-sw.js");

// 新しい版をすぐに使う（nuxt.config.ts の registerType: "autoUpdate"）
self.skipWaiting();
clientsClaim();

precacheAndRoute(self.__WB_MANIFEST);
// キャッシュした index.html を、すべての画面の表示に使う
registerRoute(
  new NavigationRoute(createHandlerBoundToURL(import.meta.env.BASE_URL)),
);

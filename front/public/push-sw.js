// プッシュ通知の受信と、通知を開いたときの処理。
// 本番では生成される sw.js から importScripts で読み込む（nuxt.config.ts の pwa）。

self.addEventListener("push", (event) => {
  let message = {};
  try {
    message = event.data?.json() ?? {};
  } catch {
    // 受信したら必ず通知を表示しないと、ブラウザに購読を取り消されるため、既定の文面で表示する
  }
  event.waitUntil(
    self.registration.showNotification(message.title || "Jibun Dashboard", {
      body: message.body,
      icon: new URL("icons/icon-192.png", self.registration.scope).href,
      // 同じ tag の通知は、重ねずに置き換わる
      tag: message.tag,
      data: { url: message.url },
    }),
  );
});

self.addEventListener("notificationclick", (event) => {
  event.notification.close();
  const url = new URL(
    event.notification.data?.url || "/",
    self.registration.scope,
  );
  event.waitUntil(
    (async () => {
      // 開いている画面は入力中の可能性があるため、移動させない。同じ画面が開いていれば前面に出す
      const windows = await self.clients.matchAll({
        type: "window",
        includeUncontrolled: true,
      });
      const trim = (pathname) => pathname.replace(/\/$/, "");
      const opened = windows.find(
        (client) => trim(new URL(client.url).pathname) === trim(url.pathname),
      );
      await (opened ? opened.focus() : self.clients.openWindow(url.href));
    })(),
  );
});

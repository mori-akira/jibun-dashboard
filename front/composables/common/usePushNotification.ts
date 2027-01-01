import { useApiClient } from "~/composables/common/useApiClient";
import { toSubscriptionId } from "~/utils/pushNotification";
import { sleep } from "~/utils/sleep";

/** この端末のプッシュ通知の状態。denied は、ブラウザや OS の設定で拒否されていることを表す。 */
export type PushNotificationStatus = "on" | "off" | "denied" | "unsupported";

// 初回は全画面のファイルをキャッシュし終えるまで使えず、通信が速くても8秒ほどかかる
const SERVICE_WORKER_TIMEOUT_MS = 60000;
const LOGOUT_API_TIMEOUT_MS = 3000;

export const usePushNotification = () => {
  const config = useRuntimeConfig();
  const vapidPublicKey = config.public.vapidPublicKey as string;
  const { getNotificationApi } = useApiClient();

  // iOS は、ホーム画面に追加したアプリの中でだけ PushManager を使える
  const isSupported = () =>
    !!vapidPublicKey &&
    "serviceWorker" in navigator &&
    "PushManager" in window &&
    "Notification" in window;

  /** Service Worker の登録を取得する。初回の表示では準備が終わっていないため、終わるまで待つ。 */
  const getRegistration = async () => {
    if (import.meta.dev) {
      // 開発サーバーは sw.js を作らないため、通知の処理だけを登録する
      await navigator.serviceWorker.register("/push-sw.js");
    }
    return await Promise.race([
      navigator.serviceWorker.ready,
      sleep(SERVICE_WORKER_TIMEOUT_MS).then(() => undefined),
    ]);
  };

  const register = async (subscription: PushSubscription) => {
    const { endpoint, keys } = subscription.toJSON();
    await getNotificationApi().putNotificationSubscriptions({
      endpoint: endpoint!,
      keys: { p256dh: keys!.p256dh!, auth: keys!.auth! },
    });
  };

  const getStatus = async (): Promise<PushNotificationStatus> => {
    if (!isSupported()) {
      return "unsupported";
    }
    if (Notification.permission === "denied") {
      return "denied";
    }
    const registration = await getRegistration();
    if (!registration) {
      return "unsupported";
    }
    return (await registration.pushManager.getSubscription()) ? "on" : "off";
  };

  /** この端末で通知を受け取る。許可を求めるため、ユーザーの操作から直接呼ぶこと。 */
  const enable = async () => {
    // iOS は、操作の直後でないと許可を求められない。ほかの処理を待つ前に呼ぶ
    if ((await Notification.requestPermission()) !== "granted") {
      return;
    }
    const registration = await getRegistration();
    if (!registration) {
      throw new Error("Service worker is not ready");
    }
    const subscription = await registration.pushManager.subscribe({
      userVisibleOnly: true,
      applicationServerKey: vapidPublicKey,
    });
    try {
      await register(subscription);
    } catch (err) {
      // 登録できなければ通知は届かないため、オンに見えないよう戻す
      await subscription.unsubscribe();
      throw err;
    }
  };

  /** この端末で通知を受け取るのをやめる。 */
  const disable = async (timeout?: number) => {
    const registration = await navigator.serviceWorker.getRegistration();
    const subscription = await registration?.pushManager.getSubscription();
    if (!subscription) {
      return;
    }
    const subscriptionId = await toSubscriptionId(subscription.endpoint);
    await subscription.unsubscribe();
    try {
      await getNotificationApi().deleteNotificationSubscriptions(
        subscriptionId,
        { timeout },
      );
    } catch (err) {
      // 無効になった購読は次の送信時に消えるため、失敗しても通知は届かない
      console.error(err);
    }
  };

  /** ログアウト時に通知を止める。失敗してもログアウトは続ける。 */
  const disableOnLogout = async () => {
    if (!isSupported()) {
      return;
    }
    try {
      await disable(LOGOUT_API_TIMEOUT_MS);
    } catch (err) {
      console.error(err);
    }
  };

  /** 起動時に、ブラウザの購読を登録し直す。ブラウザが購読を更新しても、通知が届き続けるようにする。 */
  const syncSubscription = async () => {
    if (!isSupported() || Notification.permission !== "granted") {
      return;
    }
    try {
      const registration = await navigator.serviceWorker.getRegistration();
      const subscription = await registration?.pushManager.getSubscription();
      if (subscription) {
        await register(subscription);
      }
    } catch (err) {
      console.error(err);
    }
  };

  return { getStatus, enable, disable, disableOnLogout, syncSubscription };
};

import notifier from "./Notifier";

const intervalMillis = 5000; // 5 seconds

/**
 * Closes browser notifications that have an expiration time, see closeExpiredNotifications. This only works while the
 * web app is open. It also covers notifications that were shown by the service worker, or before a reload.
 */
class NotificationExpirer {
  constructor() {
    this.timer = null;
  }

  startWorker() {
    if (this.timer !== null) {
      return;
    }
    console.log(`[NotificationExpirer] Starting worker`);
    this.timer = setInterval(() => notifier.closeExpired(), intervalMillis);
  }

  stopWorker() {
    clearInterval(this.timer);
    this.timer = null;
  }
}

const notificationExpirer = new NotificationExpirer();
export default notificationExpirer;

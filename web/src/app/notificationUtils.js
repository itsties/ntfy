// This is a separate file since the other utils import `config.js`, which depends on `window`
// and cannot be used in the service worker

import emojisMapped from "./emojisMapped";
import { ACTION_HTTP, ACTION_VIEW } from "./actions";

const toEmojis = (tags) => {
  if (!tags) return [];
  return tags.filter((tag) => tag in emojisMapped).map((tag) => emojisMapped[tag]);
};

export const formatTitle = (m) => {
  const emojiList = toEmojis(m.tags);
  if (emojiList.length > 0) {
    return `${emojiList.join(" ")} ${m.title}`;
  }
  return m.title;
};

const formatTitleWithDefault = (m, fallback) => {
  if (m.title) {
    return formatTitle(m);
  }
  return fallback;
};

export const formatMessage = (m) => {
  if (m.title) {
    return m.message || "";
  }
  const emojiList = toEmojis(m.tags);
  if (emojiList.length > 0) {
    return `${emojiList.join(" ")} ${m.message || ""}`;
  }
  return m.message || "";
};

export const imageRegex = /\.(png|jpe?g|gif|webp)$/i;
export const isImage = (attachment) => {
  if (!attachment) return false;

  // if there's a type, only take that into account
  if (attachment.type) {
    return attachment.type.startsWith("image/");
  }

  // otherwise, check the extension
  return attachment.name?.match(imageRegex) || attachment.url?.match(imageRegex);
};

export const icon = "/static/images/ntfy.png";
export const badge = "/static/images/ntfy-mask.svg";

// Only http(s) icon URLs are honored, mirroring the server-side X-Icon validation;
// anything else (data:, javascript:, relative, malformed) falls back to the default icon.
export const validMessageIcon = (url) => {
  if (!url || typeof url !== "string") return false;
  try {
    const { protocol } = new URL(url);
    return protocol === "http:" || protocol === "https:";
  } catch {
    return false;
  }
};

// More steps than this are too narrow to tell apart, and are shown as a continuous bar
export const progressStepsMax = 20;

/**
 * Computes how to show the progress of a message: null if there is none (or if it is complete), otherwise the
 * percentage (undefined if indeterminate), and the number of steps if it should be shown in steps.
 */
export const progressInfo = (message) => {
  const { progress } = message;
  if (!progress) return null;
  if (progress.indeterminate) return { indeterminate: true };
  const { value, max } = progress;
  if (!(max > 0) || !(value >= 0) || value >= max) return null;
  const percent = Math.floor((value * 100) / max);
  return max <= progressStepsMax ? { percent, value, steps: max } : { percent };
};

/**
 * Formats the remaining time of a message's countdown, e.g. "44:12" or "1:05:00"; null if there is none, or it is over
 */
export const countdownText = (message, nowMillis) => {
  const seconds = Math.ceil((message.countdown ?? 0) - nowMillis / 1000);
  if (seconds <= 0) return null;
  const pad = (n) => String(n).padStart(2, "0");
  const hours = Math.floor(seconds / 3600);
  const minutes = Math.floor((seconds % 3600) / 60);
  return hours > 0 ? `${hours}:${pad(minutes)}:${pad(seconds % 60)}` : `${minutes}:${pad(seconds % 60)}`;
};

/**
 * Computes a unique notification tag scoped by baseUrl, topic, and sequence ID.
 * This ensures notifications from different topics with the same sequence ID don't collide.
 */
export const notificationTag = (baseUrl, topic, sequenceId) => `${baseUrl}/${topic}/${sequenceId}`;

export const toNotificationParams = ({ message, defaultTitle, topicRoute, baseUrl, topic }) => {
  const image = isImage(message.attachment) ? message.attachment.url : undefined;
  const notificationIcon = validMessageIcon(message.icon) ? message.icon : icon;
  const sequenceId = message.sequence_id || message.id;
  const tag = notificationTag(baseUrl, topic, sequenceId);
  const subscriptionId = `${baseUrl}/${topic}`;

  // https://developer.mozilla.org/en-US/docs/Web/API/Notifications_API
  return [
    formatTitleWithDefault(message, defaultTitle),
    {
      body: formatMessage(message),
      badge,
      icon: notificationIcon,
      image,
      timestamp: message.time * 1000,
      tag, // Scoped by baseUrl/topic/sequenceId to avoid cross-topic collisions
      renotify: true,
      silent: false,
      // This is used by the notification onclick event
      data: {
        subscriptionId,
        message,
        topicRoute,
      },
      actions: message.actions
        ?.filter(({ action }) => action === ACTION_VIEW || action === ACTION_HTTP)
        .map(({ label }) => ({
          action: label,
          title: label,
        })),
    },
  ];
};

export const messageWithSequenceId = (message) => {
  if (message.sequenceId) {
    return message;
  }
  return { ...message, sequenceId: message.sequence_id || message.id };
};

/**
 * Returns true if the notification of a message should not be shown anymore. The message itself is kept.
 */
export const notificationExpired = (message) => message.notification_expiry > 0 && message.notification_expiry * 1000 <= Date.now();

/**
 * Closes all browser notifications that are expired. Browsers cannot do this by themselves.
 */
export const closeExpiredNotifications = async (registration) => {
  const notifications = await registration.getNotifications();
  notifications.filter((n) => n.data?.message && notificationExpired(n.data.message)).forEach((n) => n.close());
};

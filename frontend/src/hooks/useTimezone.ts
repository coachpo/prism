import { useEffect, useState, useSyncExternalStore } from "react";
import { useLocale } from "@/i18n/useLocale";
import {
  currentUserTimezonePreference,
  DEFAULT_TIMEZONE_KEY,
  formatTimestamp,
  formatTimestampWithZone,
  getUserTimezonePreference,
  subscribeUserTimezonePreference,
} from "@/lib/timezone";

function getBrowserTimezone(): string {
  try {
    return Intl.DateTimeFormat().resolvedOptions().timeZone || "UTC";
  } catch {
    return "UTC";
  }
}

export function useTimezone() {
  const { locale } = useLocale();
  const preference = useSyncExternalStore(subscribeUserTimezonePreference, currentUserTimezonePreference);
  const timezone = preference === undefined ? null : preference ?? getBrowserTimezone();
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let mounted = true;

    const loadTimezone = async () => {
      try {
        await getUserTimezonePreference(DEFAULT_TIMEZONE_KEY);
      } catch {
        // Keep an unread preference unresolved; formatting already uses the
        // browser timezone. Explicit refresh errors still belong to its caller.
      } finally {
        if (mounted) {
          setLoading(false);
        }
      }
    };

    loadTimezone();

    return () => {
      mounted = false;
    };
  }, []);

  const format = (isoString: string, options?: Intl.DateTimeFormatOptions) => {
    const effectiveTimezone = timezone ?? getBrowserTimezone();
    return formatTimestamp(isoString, effectiveTimezone, options, locale);
  };

  // 带偏移量后缀。新鲜度条与详情页的绝对时间用它：同屏并排着后端的 UTC 串时，
  // 不标时区就分不出「差三小时」是数据延迟还是换算差。
  const formatWithZone = (
    isoString: string,
    options?: Intl.DateTimeFormatOptions,
  ) => {
    const effectiveTimezone = timezone ?? getBrowserTimezone();
    return formatTimestampWithZone(isoString, effectiveTimezone, options, locale);
  };

  return {
    timezone,
    format,
    formatWithZone,
    loading: loading && preference === undefined,
    refresh: async () => {
      await getUserTimezonePreference(DEFAULT_TIMEZONE_KEY, true);
      return currentUserTimezonePreference() ?? getBrowserTimezone();
    },
  };
}

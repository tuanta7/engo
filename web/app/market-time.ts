import type { UTCTimestamp } from "lightweight-charts";

const marketTimeZone = "Asia/Ho_Chi_Minh";
const marketOffsetSeconds = 7 * 60 * 60;

// lightweight-charts has no time zones and labels every time as UTC.
export function toChartTime(isoTime: string) {
  return (Date.parse(isoTime) / 1000 + marketOffsetSeconds) as UTCTimestamp;
}

export function formatDateTime(isoTime: string) {
  return new Date(isoTime).toLocaleString("en-GB", {
    timeZone: marketTimeZone,
    dateStyle: "short",
    timeStyle: "short",
  });
}

export function formatDay(isoTime: string) {
  return new Date(isoTime).toLocaleDateString("en-GB", {
    timeZone: marketTimeZone,
  });
}

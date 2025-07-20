import { dayjs, type TDate } from "./dayjs";

export function getRelativeTime(date: TDate): string {
  return dayjs(date).fromNow();
}

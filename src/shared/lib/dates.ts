import { dayjs, type TDate } from "../services/dayjs";

export function getRelativeTime(date: TDate): string {
  return dayjs(date).fromNow();
}

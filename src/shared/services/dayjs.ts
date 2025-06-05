import dayjs, { type Dayjs } from "dayjs";
import relativeTime from "dayjs/plugin/relativeTime";
import customParseFormat from "dayjs/plugin/customParseFormat";
import updateLocale from "dayjs/plugin/updateLocale";
import advancedFormat from "dayjs/plugin/advancedFormat";
import quarterOfYear from "dayjs/plugin/quarterOfYear";
import localizedFormat from "dayjs/plugin/localizedFormat";
import isoWeek from "dayjs/plugin/isoWeek";
import utc from "dayjs/plugin/utc";
import ru from "dayjs/locale/ru";
import "dayjs/locale/en";

dayjs.extend(relativeTime);
dayjs.extend(customParseFormat);
dayjs.extend(updateLocale);
dayjs.extend(advancedFormat);
dayjs.extend(quarterOfYear);
dayjs.extend(localizedFormat);
dayjs.extend(isoWeek);
dayjs.extend(utc);

type TDate = string | number | Date | Dayjs;

dayjs.updateLocale("ru", {
  formats: {
    ...ru.formats,
    lll: "D MMMM YYYY г. H:mm",
    LLLL: "dddd, D MMMM YYYY г. H:mm",
  },
});

dayjs.locale("ru");

export { dayjs, type TDate };

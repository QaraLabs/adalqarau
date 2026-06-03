import { ChevronLeft, ChevronRight, X } from "lucide-react";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover";
import { cn } from "@/lib/utils";
import { getLocale } from "@/paraglide/runtime.js";

const copyByLocale = {
  ru: {
    weekdays: ["Пн", "Вт", "Ср", "Чт", "Пт", "Сб", "Вс"],
    months: [
      "Январь",
      "Февраль",
      "Март",
      "Апрель",
      "Май",
      "Июнь",
      "Июль",
      "Август",
      "Сентябрь",
      "Октябрь",
      "Ноябрь",
      "Декабрь",
    ],
    clearDate: "Очистить дату",
  },
  en: {
    weekdays: ["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"],
    months: [
      "January",
      "February",
      "March",
      "April",
      "May",
      "June",
      "July",
      "August",
      "September",
      "October",
      "November",
      "December",
    ],
    clearDate: "Clear date",
  },
  kk: {
    weekdays: ["Дс", "Сс", "Ср", "Бс", "Жм", "Сб", "Жс"],
    months: [
      "Қаңтар",
      "Ақпан",
      "Наурыз",
      "Сәуір",
      "Мамыр",
      "Маусым",
      "Шілде",
      "Тамыз",
      "Қыркүйек",
      "Қазан",
      "Қараша",
      "Желтоқсан",
    ],
    clearDate: "Күнді тазарту",
  },
} as const;

type DatePickerProps = {
  value?: string;
  placeholder?: string;
  onChange: (value: string) => void;
  className?: string;
};

function parseDateValue(value?: string): Date | null {
  if (!value) return null;
  const [year, month, day] = value.split("-").map(Number);
  if (!year || !month || !day) return null;
  return new Date(year, month - 1, day);
}

function toDateValue(date: Date): string {
  const year = date.getFullYear();
  const month = String(date.getMonth() + 1).padStart(2, "0");
  const day = String(date.getDate()).padStart(2, "0");
  return `${year}-${month}-${day}`;
}

function formatDisplayDate(value?: string): string {
  const date = parseDateValue(value);
  if (!date) return "";

  const day = String(date.getDate()).padStart(2, "0");
  const month = String(date.getMonth() + 1).padStart(2, "0");
  const year = date.getFullYear();

  return `${day}.${month}.${year}`;
}

function getMonthDays(viewDate: Date): Date[] {
  const year = viewDate.getFullYear();
  const month = viewDate.getMonth();
  const firstOfMonth = new Date(year, month, 1);
  const firstWeekdayOffset = (firstOfMonth.getDay() + 6) % 7;
  const calendarStart = new Date(year, month, 1 - firstWeekdayOffset);

  return Array.from({ length: 42 }, (_, index) => {
    const day = new Date(calendarStart);
    day.setDate(calendarStart.getDate() + index);
    return day;
  });
}

export function DatePicker({
  value,
  placeholder = "dd.mm.yyyy",
  onChange,
  className,
}: DatePickerProps) {
  const locale = getLocale();
  const copy = copyByLocale[locale];
  const selectedDate = parseDateValue(value);
  const [open, setOpen] = useState(false);
  const [viewDate, setViewDate] = useState<Date>(selectedDate ?? new Date());

  const monthDays = getMonthDays(viewDate);
  const displayValue = formatDisplayDate(value);

  return (
    <Popover
      open={open}
      onOpenChange={(nextOpen) => {
        setOpen(nextOpen);
        if (nextOpen) setViewDate(selectedDate ?? new Date());
      }}
    >
      <PopoverTrigger asChild>
        <Button
          variant="outline"
          className={cn(
            "h-9 w-full justify-between rounded-xl px-3 text-sm font-normal",
            !displayValue && "text-muted-foreground",
            className,
          )}
        >
          <span>{displayValue || placeholder}</span>
          {value ? (
            <span
              aria-label={copy.clearDate}
              className="rounded-full p-0.5 text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
              onClick={(event) => {
                event.preventDefault();
                event.stopPropagation();
                onChange("");
              }}
            >
              <X className="size-3.5" />
            </span>
          ) : null}
        </Button>
      </PopoverTrigger>
      <PopoverContent className="w-[19rem] rounded-2xl p-3" align="start">
        <div className="flex items-center justify-between pb-3">
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            className="rounded-full"
            onClick={() =>
              setViewDate(
                new Date(viewDate.getFullYear(), viewDate.getMonth() - 1, 1),
              )
            }
          >
            <ChevronLeft className="size-4" />
          </Button>
          <div className="text-sm font-medium">
            {copy.months[viewDate.getMonth()]} {viewDate.getFullYear()}
          </div>
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            className="rounded-full"
            onClick={() =>
              setViewDate(
                new Date(viewDate.getFullYear(), viewDate.getMonth() + 1, 1),
              )
            }
          >
            <ChevronRight className="size-4" />
          </Button>
        </div>

        <div className="grid grid-cols-7 gap-1 pb-2">
          {copy.weekdays.map((label) => (
            <div
              key={label}
              className="flex h-8 items-center justify-center text-xs text-muted-foreground"
            >
              {label}
            </div>
          ))}
        </div>

        <div className="grid grid-cols-7 gap-1">
          {monthDays.map((date) => {
            const dateValue = toDateValue(date);
            const isSelected = dateValue === value;
            const isCurrentMonth = date.getMonth() === viewDate.getMonth();

            return (
              <Button
                key={dateValue}
                type="button"
                variant={isSelected ? "default" : "ghost"}
                size="icon-sm"
                className={cn(
                  "rounded-full text-sm",
                  !isCurrentMonth && "text-muted-foreground/45",
                )}
                onClick={() => {
                  onChange(dateValue);
                  setOpen(false);
                }}
              >
                {date.getDate()}
              </Button>
            );
          })}
        </div>
      </PopoverContent>
    </Popover>
  );
}

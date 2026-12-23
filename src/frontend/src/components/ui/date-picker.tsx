import { ChevronLeft, ChevronRight, X } from "lucide-react";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages.js";

type DatePickerProps = {
  /** Names the control; the button itself shows only the date. */
  label?: string;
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
  label,
  value,
  placeholder = m.date_picker_placeholder(),
  onChange,
  className,
}: DatePickerProps) {
  const weekdays = [
    m.date_picker_weekday_mon(),
    m.date_picker_weekday_tue(),
    m.date_picker_weekday_wed(),
    m.date_picker_weekday_thu(),
    m.date_picker_weekday_fri(),
    m.date_picker_weekday_sat(),
    m.date_picker_weekday_sun(),
  ];
  const months = [
    m.date_picker_month_january(),
    m.date_picker_month_february(),
    m.date_picker_month_march(),
    m.date_picker_month_april(),
    m.date_picker_month_may(),
    m.date_picker_month_june(),
    m.date_picker_month_july(),
    m.date_picker_month_august(),
    m.date_picker_month_september(),
    m.date_picker_month_october(),
    m.date_picker_month_november(),
    m.date_picker_month_december(),
  ];
  const selectedDate = parseDateValue(value);
  const [open, setOpen] = useState(false);
  const [viewDate, setViewDate] = useState<Date>(
    () => selectedDate ?? new Date(),
  );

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
      <div className={cn("flex min-w-0 items-center gap-1", className)}>
        <PopoverTrigger asChild>
          <Button
            type="button"
            variant="outline"
            aria-label={
              label ? `${label}: ${displayValue || placeholder}` : undefined
            }
            className={cn(
              "h-9 min-w-0 flex-1 justify-between rounded-sm px-3 text-sm font-normal",
              !displayValue && "text-muted-foreground",
            )}
          >
            <span>{displayValue || placeholder}</span>
          </Button>
        </PopoverTrigger>
        {value ? (
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            aria-label={m.date_picker_clear_date()}
            onClick={() => onChange("")}
          >
            <X className="size-3.5" />
          </Button>
        ) : null}
      </div>
      <PopoverContent className="w-[19rem] rounded-md p-3" align="start">
        <div className="flex items-center justify-between pb-3">
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            className="rounded-full"
            aria-label={m.date_picker_previous_month()}
            onClick={() =>
              setViewDate(
                new Date(viewDate.getFullYear(), viewDate.getMonth() - 1, 1),
              )
            }
          >
            <ChevronLeft className="size-4" />
          </Button>
          <div className="text-sm font-medium">
            {months[viewDate.getMonth()]} {viewDate.getFullYear()}
          </div>
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            className="rounded-full"
            aria-label={m.date_picker_next_month()}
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
          {weekdays.map((label) => (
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
                aria-label={formatDisplayDate(dateValue)}
                aria-pressed={isSelected}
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

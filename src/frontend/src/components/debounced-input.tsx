import type { ComponentProps } from "react";
import { useEffect, useRef, useState } from "react";
import { Input } from "@/components/ui/input";

const TYPING_PAUSE_MS = 300;

/**
 * An input that reports its value once typing pauses or Enter is pressed. A
 * filter bound to the URL needs it: each key press would otherwise start a
 * request and add a history entry.
 */
export function DebouncedInput({
  value,
  onValueChange,
  ...props
}: Omit<ComponentProps<typeof Input>, "value" | "onChange" | "onKeyDown"> & {
  value: string;
  onValueChange: (value: string) => void;
}) {
  const [draft, setDraft] = useState(value);
  const onValueChangeRef = useRef(onValueChange);

  useEffect(() => {
    onValueChangeRef.current = onValueChange;
  }, [onValueChange]);

  // The URL also changes from outside: a cleared filter, back and forward.
  useEffect(() => {
    setDraft(value);
  }, [value]);

  useEffect(() => {
    if (draft === value) return;
    const timeout = window.setTimeout(
      () => onValueChangeRef.current(draft),
      TYPING_PAUSE_MS,
    );
    return () => window.clearTimeout(timeout);
  }, [draft, value]);

  return (
    <Input
      {...props}
      value={draft}
      onChange={(event) => setDraft(event.target.value)}
      onKeyDown={(event) => {
        if (event.key === "Enter" && draft !== value) onValueChange(draft);
      }}
    />
  );
}

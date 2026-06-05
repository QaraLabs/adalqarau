import type { User } from "@/shared/api/proto";

export function getUserDisplayName(user: User | null | undefined) {
  return user?.name?.trim() || user?.username?.trim() || "";
}

export function getUserInitials(user: User | null | undefined) {
  const displayName = getUserDisplayName(user);

  if (!displayName) return "";

  const parts = displayName.split(/\s+/).filter(Boolean);
  const initials =
    parts.length > 1
      ? parts.map((part) => part[0]).join("")
      : displayName.slice(0, 2);

  return initials.toUpperCase();
}

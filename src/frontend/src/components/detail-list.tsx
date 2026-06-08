import type { ReactNode } from "react";
import {
  Item,
  ItemActions,
  ItemContent,
  ItemDescription,
  ItemGroup,
  ItemTitle,
} from "@/components/ui/item";
import { cn } from "@/lib/utils";

interface DetailListProps {
  className?: string;
  children: ReactNode;
}

interface DetailListItemProps {
  title: ReactNode;
  description?: ReactNode;
  action?: ReactNode;
}

interface InfoItemProps {
  label: ReactNode;
  value: ReactNode;
}

function DetailList({ className, children }: DetailListProps) {
  return <ItemGroup className={cn("gap-2", className)}>{children}</ItemGroup>;
}

function DetailListItem({ title, description, action }: DetailListItemProps) {
  return (
    <Item variant="muted" size="sm">
      <ItemContent>
        <ItemTitle>{title}</ItemTitle>
        {description ? <ItemDescription>{description}</ItemDescription> : null}
      </ItemContent>
      {action ? <ItemActions>{action}</ItemActions> : null}
    </Item>
  );
}

function InfoItem({ label, value }: InfoItemProps) {
  return (
    <div className="flex flex-col gap-1">
      <p className="text-xs text-muted-foreground">{label}</p>
      <div className="text-sm font-medium">{value ?? "-"}</div>
    </div>
  );
}

DetailList.Item = DetailListItem;
DetailList.InfoItem = InfoItem;

export { DetailList };

import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import {
  Field,
  FieldGroup,
  FieldLabel,
  FieldLegend,
  FieldSet,
} from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import {
  useSetUserRoles,
  useUpdateUserName,
  useUpdateUserRegions,
} from "@/lib/api/auth";
import {
  ALL_REGIONS,
  ALL_ROLES,
  useRegionLabels,
  useRoleLabels,
} from "@/lib/bindings";
import { m } from "@/paraglide/messages.js";

export type ManagedUser = {
  username: string;
  name: string;
  roles: number[];
  regions: number[];
};

export function EditUserDialog({
  user,
  onClose,
}: {
  user: ManagedUser;
  onClose: () => void;
}) {
  const roleLabels = useRoleLabels();
  const regionLabels = useRegionLabels();
  const [name, setName] = useState(user.name);
  const [roles, setRoles] = useState<number[]>(user.roles);
  const [regions, setRegions] = useState<number[]>(user.regions);
  const [saved, setSaved] = useState(user);

  const nameMutation = useUpdateUserName();
  const rolesMutation = useSetUserRoles();
  const regionsMutation = useUpdateUserRegions();
  const isPending =
    nameMutation.isPending ||
    rolesMutation.isPending ||
    regionsMutation.isPending;

  async function handleSave() {
    const ops: Promise<unknown>[] = [];
    const updated = { ...saved };
    if (name !== saved.name)
      ops.push(
        nameMutation.mutateAsync({ username: user.username, name }).then(() => {
          updated.name = name;
        }),
      );
    if (!sameValues(roles, saved.roles))
      ops.push(
        rolesMutation
          .mutateAsync({ username: user.username, roles })
          .then(() => {
            updated.roles = roles;
          }),
      );
    if (!sameValues(regions, saved.regions))
      ops.push(
        regionsMutation
          .mutateAsync({ username: user.username, regions })
          .then(() => {
            updated.regions = regions;
          }),
      );
    if (ops.length === 0) {
      onClose();
      return;
    }

    const results = await Promise.allSettled(ops);
    setSaved(updated);
    if (results.every((result) => result.status === "fulfilled")) onClose();
  }

  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="max-w-lg">
        <DialogHeader>
          <DialogTitle>
            {m.admin_edit_user_title({ username: user.username })}
          </DialogTitle>
        </DialogHeader>
        <FieldGroup>
          <Field>
            <FieldLabel htmlFor="edit-user-name">
              {m.admin_edit_user_name()}
            </FieldLabel>
            <Input
              id="edit-user-name"
              value={name}
              onChange={(event) => setName(event.target.value)}
              placeholder={m.admin_edit_user_name_placeholder()}
            />
          </Field>
          <FieldSet>
            <FieldLegend variant="label">{m.account_roles()}</FieldLegend>
            <div className="flex flex-wrap gap-3">
              {ALL_ROLES.map((role) => (
                <FieldLabel key={role}>
                  <Checkbox
                    checked={roles.includes(role)}
                    onCheckedChange={(checked) =>
                      setRoles((current) =>
                        checked
                          ? [...current, role]
                          : current.filter((value) => value !== role),
                      )
                    }
                  />
                  {roleLabels[role]}
                </FieldLabel>
              ))}
            </div>
          </FieldSet>
          <FieldSet>
            <FieldLegend variant="label">{m.account_regions()}</FieldLegend>
            <div className="grid max-h-48 grid-cols-2 gap-1.5 overflow-y-auto">
              {ALL_REGIONS.map((region) => (
                <FieldLabel key={region} className="text-xs">
                  <Checkbox
                    checked={regions.includes(region)}
                    onCheckedChange={(checked) =>
                      setRegions((current) =>
                        checked
                          ? [...current, region]
                          : current.filter((value) => value !== region),
                      )
                    }
                  />
                  {regionLabels[region]}
                </FieldLabel>
              ))}
            </div>
          </FieldSet>
        </FieldGroup>
        <DialogFooter>
          <Button type="button" variant="outline" onClick={onClose}>
            {m.common_cancel()}
          </Button>
          <Button type="button" onClick={handleSave} disabled={isPending}>
            {isPending ? m.common_saving() : m.common_save()}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

function sameValues(left: readonly number[], right: readonly number[]) {
  const rightValues = new Set(right);
  return (
    left.length === right.length &&
    left.every((value) => rightValues.has(value))
  );
}

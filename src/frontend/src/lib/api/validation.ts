import {
  Region,
  SortIndicator,
  SortOrder,
  UserRole,
} from "@proto/shared/v1/shared_pb";
import { z } from "zod";
import type {
  CommonFiltersInput,
  PaginationInput,
  SearchFilterInput,
  SortCriteriaInput,
} from "./proto";

const MAX_TEXT_LENGTH = 500;

export const boundedTextSchema = z.string().trim().max(MAX_TEXT_LENGTH);
export const nonEmptyTextSchema = boundedTextSchema.min(1);
export const binSchema = z.string().regex(/^\d{12}$/);
export const positiveBigIntSchema = z.bigint().positive();
export const positiveIntegerSchema = z.number().int().positive();
export const yearSchema = z
  .number()
  .int()
  .min(1991)
  // Workers report epoch time during module initialization; read the request clock.
  .refine((year) => year <= new Date().getFullYear() + 1);
export const percentageSchema = z.number().finite().min(0).max(100);

export function numericEnumSchema<T extends number>(
  enumObject: Record<string, string | number>,
) {
  const values = new Set(
    Object.values(enumObject).filter(
      (value): value is number => typeof value === "number",
    ),
  );
  return z.custom<T>(
    (value) => typeof value === "number" && values.has(value),
    "Unsupported enum value",
  );
}

export const userRolesSchema = z
  .array(
    numericEnumSchema<UserRole>(UserRole).refine(
      (role) => role !== UserRole.UNSPECIFIED,
    ),
  )
  .max(4);

export const regionSchema = numericEnumSchema<Region>(Region);
export const sortIndicatorSchema =
  numericEnumSchema<SortIndicator>(SortIndicator);
export const sortOrderSchema = numericEnumSchema<SortOrder>(SortOrder);

export const paginationSchema: z.ZodType<PaginationInput> = z.object({
  page: positiveIntegerSchema.max(100_000),
  limit: positiveIntegerSchema.max(1_000),
});

const searchFilterSchema: z.ZodType<SearchFilterInput> = z.object({
  customer: boundedTextSchema.optional(),
  supplier: boundedTextSchema.optional(),
  id: boundedTextSchema.optional(),
  customerBin: boundedTextSchema.optional(),
  supplierBin: boundedTextSchema.optional(),
  contractId: boundedTextSchema.optional(),
  tenderId: boundedTextSchema.optional(),
});

export const commonFiltersSchema: z.ZodType<CommonFiltersInput> = z.object({
  years: z.array(yearSchema).max(100).optional(),
  months: z.array(z.number().int().min(1).max(12)).max(12).optional(),
  regions: z.array(regionSchema).max(100).optional(),
  tradeMethods: z.array(boundedTextSchema).max(100).optional(),
  search: searchFilterSchema.optional(),
});

export const sortCriteriaSchema: z.ZodType<SortCriteriaInput> = z.object({
  sortField: boundedTextSchema.optional(),
  indicator: sortIndicatorSchema.optional(),
  sortOrder: sortOrderSchema.optional(),
});

export const indicatorListFiltersSchema = z.object({
  pagination: paginationSchema,
  commonFilters: commonFiltersSchema.optional(),
  sort: sortCriteriaSchema.optional(),
});

export const emptyInputSchema = z.object({}).strict();

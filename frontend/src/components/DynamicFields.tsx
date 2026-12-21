"use client";

import type { Details, Field } from "@/lib/api";

const input = "mt-1 w-full rounded-md border bg-white px-3 py-2";

// Draws a category's form from its field definitions (the same definitions the
// Go API uses to validate the answers), so a new category needs no new UI code.
export function DynamicFields({
  fields,
  values,
  errors,
  onChange,
}: {
  fields: Field[];
  values: Details;
  errors: Record<string, string>;
  onChange: (key: string, value: string | number | boolean) => void;
}) {
  if (fields.length === 0) return null;

  return (
    <div className="grid gap-5 sm:grid-cols-2">
      {fields.map((f) => {
        const id = `field-${f.key}`;
        const err = errors[f.key];
        const border = err ? "border-chili" : "border-line";
        const wide = f.type === "textarea" || f.type === "checkbox";
        const describedBy = [f.help && `${id}-help`, err && `${id}-error`].filter(Boolean).join(" ") || undefined;

        const control = (() => {
          switch (f.type) {
            case "textarea":
              return (
                <textarea
                  id={id}
                  rows={3}
                  value={(values[f.key] as string) ?? ""}
                  onChange={(e) => onChange(f.key, e.target.value)}
                  aria-invalid={!!err}
                  aria-describedby={describedBy}
                  className={`${input} ${border}`}
                />
              );
            case "select":
              return (
                <select
                  id={id}
                  value={(values[f.key] as string) ?? ""}
                  onChange={(e) => onChange(f.key, e.target.value)}
                  aria-invalid={!!err}
                  aria-describedby={describedBy}
                  className={`${input} ${border}`}
                >
                  <option value="">Choose…</option>
                  {f.options?.map((o) => (
                    <option key={o} value={o}>
                      {o}
                    </option>
                  ))}
                </select>
              );
            case "checkbox":
              return null; // drawn with its label below
            default:
              return (
                <input
                  id={id}
                  type={f.type === "number" ? "number" : f.type === "datetime" ? "datetime-local" : f.type === "phone" ? "tel" : "text"}
                  min={f.min}
                  max={f.max}
                  value={(values[f.key] as string | number) ?? ""}
                  onChange={(e) =>
                    onChange(f.key, f.type === "number" && e.target.value !== "" ? Number(e.target.value) : e.target.value)
                  }
                  aria-invalid={!!err}
                  aria-describedby={describedBy}
                  className={`${input} ${border}`}
                />
              );
          }
        })();

        return (
          <div key={f.key} className={wide ? "sm:col-span-2" : ""}>
            {f.type === "checkbox" ? (
              <label className="flex items-start gap-3">
                <input
                  id={id}
                  type="checkbox"
                  checked={values[f.key] === true}
                  onChange={(e) => onChange(f.key, e.target.checked)}
                  aria-invalid={!!err}
                  aria-describedby={describedBy}
                  className="mt-1 h-5 w-5 shrink-0 accent-ink"
                />
                <span>
                  {f.label}
                  {f.required && <span className="text-chili"> *</span>}
                </span>
              </label>
            ) : (
              <label htmlFor={id} className="font-bold">
                {f.label}
                {f.required && <span className="text-chili"> *</span>}
              </label>
            )}
            {control}
            {f.help && (
              <p id={`${id}-help`} className="mt-1 text-sm text-muted">
                {f.help}
              </p>
            )}
            {err && (
              <p id={`${id}-error`} className="mt-1 text-sm font-bold text-chili">
                {err}
              </p>
            )}
          </div>
        );
      })}
    </div>
  );
}

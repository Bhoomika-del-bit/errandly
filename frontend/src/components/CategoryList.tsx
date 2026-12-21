"use client";

import Link from "next/link";
import { tierName } from "@/lib/format";
import { useCategories } from "@/lib/useCategories";
import { Notice } from "./TaskRow";

// The categories come from the API, so the home page lists whatever the backend offers.
export function CategoryList() {
  const { categories, error } = useCategories();
  if (error) return <div className="mt-6"><Notice tone="error">{error}</Notice></div>;
  if (!categories) return <p className="mt-6 text-muted">Loading…</p>;

  return (
    <ul className="mt-6 grid gap-x-10 gap-y-6 sm:grid-cols-2">
      {categories
        .filter((c) => c.slug !== "other")
        .map((c) => (
          <li key={c.slug} className="border-l-4 border-ink pl-4">
            <Link href={`/tasks/new?category=${c.slug}`} className="font-display text-xl font-bold text-ink hover:underline">
              {c.name}
            </Link>
            <p className="mt-1 text-[15px] text-muted">{c.description}</p>
            {c.min_trust_tier > 0 && <p className="mt-1 text-sm font-bold text-slate">{tierName[c.min_trust_tier]} only</p>}
          </li>
        ))}
    </ul>
  );
}

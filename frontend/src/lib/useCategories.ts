"use client";

import { useEffect, useState } from "react";
import { api, type Category } from "./api";

// Categories rarely change, so every component shares one request per page load.
let cache: Promise<Category[]> | null = null;

export function useCategories() {
  const [categories, setCategories] = useState<Category[] | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    cache ??= api.listCategories().catch((e) => {
      cache = null; // let the next component retry
      throw e;
    });
    cache.then(setCategories).catch((e: Error) => setError(e.message));
  }, []);

  const bySlug = (slug: string) => categories?.find((c) => c.slug === slug);
  return { categories, error, bySlug };
}

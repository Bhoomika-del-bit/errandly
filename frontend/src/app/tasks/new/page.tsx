"use client";

import { useRouter, useSearchParams } from "next/navigation";
import { Suspense, useState } from "react";
import { api, ApiError, DEMO_CUSTOMER_ID, type Category, type Details } from "@/lib/api";
import { AREAS, proofName, tierName } from "@/lib/format";
import { useCategories } from "@/lib/useCategories";
import { DynamicFields } from "@/components/DynamicFields";
import { Notice } from "@/components/TaskRow";

const field = "mt-1 w-full rounded-md border border-line bg-white px-3 py-2";

export default function NewTaskPage() {
  return (
    <Suspense>
      <NewTask />
    </Suspense>
  );
}

function NewTask() {
  const params = useSearchParams();
  const { categories, error } = useCategories();
  const [slug, setSlug] = useState(params.get("category") ?? "");
  const chosen = categories?.find((c) => c.slug === slug);

  if (error) return <Notice tone="error">{error}</Notice>;
  if (!categories) return <p className="text-muted">Loading…</p>;

  if (!chosen) {
    return (
      <div>
        <h1 className="text-4xl font-extrabold">What do you need done?</h1>
        <p className="mt-2 text-muted">Pick the kind of errand. The form then asks only what a runner needs to know.</p>
        <ul className="mt-8 grid gap-4 sm:grid-cols-2">
          {categories.map((c) => (
            <li key={c.slug}>
              <button
                onClick={() => setSlug(c.slug)}
                className="h-full w-full rounded-lg border border-line bg-white p-5 text-left hover:border-ink"
              >
                <span className="font-display text-xl font-bold text-ink">{c.name}</span>
                <span className="mt-1 block text-[15px] text-muted">{c.description}</span>
                {c.min_trust_tier > 0 && (
                  <span className="mt-3 inline-block rounded-full bg-ink-soft px-3 py-0.5 text-sm font-bold text-ink">
                    {tierName[c.min_trust_tier]} only
                  </span>
                )}
              </button>
            </li>
          ))}
        </ul>
      </div>
    );
  }

  return <ErrandForm category={chosen} onBack={() => setSlug("")} />;
}

function ErrandForm({ category, onBack }: { category: Category; onBack: () => void }) {
  const router = useRouter();
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [area, setArea] = useState(0);
  const [address, setAddress] = useState("");
  const [deadline, setDeadline] = useState("");
  const [budget, setBudget] = useState("300");
  const [womenOnly, setWomenOnly] = useState(false);
  const [details, setDetails] = useState<Details>({});
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);

  function setDetail(key: string, value: string | number | boolean) {
    setDetails((d) => ({ ...d, [key]: value }));
    setFieldErrors((errs) => {
      const rest = { ...errs };
      delete rest[key]; // clear that field's error as they fix it
      return rest;
    });
  }

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    const rupees = Number(budget);
    if (!Number.isFinite(rupees) || rupees < 0) {
      setError("Enter the budget as a number of rupees, for example 300.");
      return;
    }
    // Send only answered fields; unticked boxes and empty inputs mean "not given".
    const answered = Object.fromEntries(Object.entries(details).filter(([, v]) => v !== "" && v !== false));
    const spot = AREAS[area];
    setSaving(true);
    try {
      const task = await api.createTask({
        customer_id: DEMO_CUSTOMER_ID,
        category: category.slug,
        title: title.trim(),
        description: description.trim(),
        city: spot.city,
        address: address.trim() || spot.label.split(",")[0],
        lat: spot.lat,
        lng: spot.lng,
        deadline: deadline ? new Date(deadline).toISOString() : undefined,
        budget_paise: Math.round(rupees * 100),
        details: answered,
        women_runner_only: womenOnly,
      });
      router.push(`/tasks/${task.id}`);
    } catch (err) {
      if (err instanceof ApiError && Object.keys(err.fields).length > 0) {
        setFieldErrors(err.fields);
        setError("Some answers need fixing. They're marked in red above.");
      } else {
        setError((err as Error).message);
      }
      setSaving(false);
    }
  }

  return (
    <div className="max-w-2xl">
      <button onClick={onBack} className="text-[15px] font-bold text-ink hover:underline">
        Choose a different kind of errand
      </button>
      <h1 className="mt-3 text-4xl font-extrabold">{category.name}</h1>
      <p className="mt-2 text-muted">
        {tierName[category.min_trust_tier]} can take this. To finish, the runner sends {proofName[category.proof_type]}.
      </p>

      <form onSubmit={submit} className="mt-8 space-y-8" noValidate>
        <section className="space-y-5">
          <label className="block">
            <span className="font-bold">
              Sum it up in one line<span className="text-chili"> *</span>
            </span>
            <input
              required
              minLength={3}
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              placeholder="Meet my parents at the airport and see them into a cab"
              className={field}
            />
          </label>
          <label className="block">
            <span className="font-bold">Anything else the runner should know</span>
            <textarea rows={2} value={description} onChange={(e) => setDescription(e.target.value)} className={field} />
          </label>
        </section>

        {category.fields.length > 0 && (
          <section className="border-t border-line pt-6">
            <h2 className="mb-4 text-xl font-bold">{category.name} details</h2>
            <DynamicFields fields={category.fields} values={details} errors={fieldErrors} onChange={setDetail} />
          </section>
        )}

        <section className="grid gap-5 border-t border-line pt-6 sm:grid-cols-2">
          <label className="block">
            <span className="font-bold">Area</span>
            <select value={area} onChange={(e) => setArea(Number(e.target.value))} className={field}>
              {AREAS.map((a, i) => (
                <option key={a.label} value={i}>
                  {a.label}
                </option>
              ))}
            </select>
          </label>
          <label className="block">
            <span className="font-bold">Exact place</span>
            <input value={address} onChange={(e) => setAddress(e.target.value)} placeholder="Building, street or landmark" className={field} />
          </label>
          <label className="block">
            <span className="font-bold">Needed by</span>
            <input type="datetime-local" value={deadline} onChange={(e) => setDeadline(e.target.value)} className={field} />
          </label>
          <label className="block">
            <span className="font-bold">Budget (₹)</span>
            <input inputMode="numeric" value={budget} onChange={(e) => setBudget(e.target.value)} className={field} />
          </label>
          <label className="flex items-start gap-3 sm:col-span-2">
            <input
              type="checkbox"
              checked={womenOnly}
              onChange={(e) => setWomenOnly(e.target.checked)}
              className="mt-1 h-5 w-5 accent-ink"
            />
            <span>Only show this errand to women runners</span>
          </label>
        </section>

        {error && <Notice tone="error">{error}</Notice>}

        <button
          type="submit"
          disabled={saving}
          className="rounded-md bg-ink px-6 py-3 font-bold text-white hover:bg-ink/90 disabled:opacity-60"
        >
          {saving ? "Posting…" : "Post errand"}
        </button>
      </form>
    </div>
  );
}

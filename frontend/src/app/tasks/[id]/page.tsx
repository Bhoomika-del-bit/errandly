"use client";

import Link from "next/link";
import { useParams } from "next/navigation";
import { useCallback, useEffect, useState } from "react";
import { api, DEMO_CUSTOMER_ID, DEMO_RUNNER_ID, type Status, type TaskDetail } from "@/lib/api";
import { proofName, rupees, statusLabel, statusTone, tierName, when } from "@/lib/format";
import { useCategories } from "@/lib/useCategories";
import { RouteTimeline } from "@/components/RouteTimeline";
import { Notice } from "@/components/TaskRow";

// The next step each side can take. Until sign-in exists, both appear on this page.
const actions: Partial<Record<Status, { to: Status; label: string; who: "runner" | "customer"; danger?: boolean }[]>> = {
  posted: [
    { to: "accepted", label: "Accept as runner", who: "runner" },
    { to: "cancelled", label: "Cancel errand", who: "customer", danger: true },
  ],
  accepted: [
    { to: "in_progress", label: "Start errand", who: "runner" },
    { to: "cancelled", label: "Cancel errand", who: "customer", danger: true },
  ],
  in_progress: [{ to: "proof_uploaded", label: "Send proof", who: "runner" }],
  proof_uploaded: [
    { to: "completed", label: "Confirm it's done", who: "customer" },
    { to: "in_progress", label: "Send back to runner", who: "customer" },
  ],
};

export default function TaskPage() {
  const { id } = useParams<{ id: string }>();
  const [task, setTask] = useState<TaskDetail | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const { bySlug } = useCategories();

  const load = useCallback(() => {
    api
      .getTask(id)
      .then(setTask)
      .catch((e: Error) => setError(e.message));
  }, [id]);

  useEffect(load, [load]);

  async function move(to: Status, who: "runner" | "customer") {
    setBusy(true);
    setError("");
    try {
      await api.updateStatus(id, {
        status: to,
        actor_id: who === "runner" ? DEMO_RUNNER_ID : DEMO_CUSTOMER_ID,
        runner_id: to === "accepted" ? DEMO_RUNNER_ID : undefined,
        note: statusLabel[to],
      });
      load();
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(false);
    }
  }

  if (error && !task) return <Notice tone="error">{error}</Notice>;
  if (!task) return <p className="text-muted">Loading errand…</p>;

  const category = bySlug(task.category);
  // Show the category's answers in the order its form asks them, with its labels.
  const answers = (category?.fields ?? [])
    .filter((f) => task.details[f.key] !== undefined && task.details[f.key] !== "")
    .map((f) => {
      const v = task.details[f.key];
      const shown =
        f.type === "checkbox" ? (v ? "Yes" : "No") : f.type === "datetime" ? when(String(v)) : String(v);
      return { key: f.key, label: f.label, shown };
    });

  return (
    <div>
      <Link href="/tasks" className="text-[15px] font-bold text-ink hover:underline">
        All errands
      </Link>

      <div className="mt-4 grid gap-10 md:grid-cols-[1.4fr_1fr]">
        <section>
          <span className={`rounded-full px-3 py-1 text-sm font-bold ${statusTone[task.status]}`}>
            {statusLabel[task.status]}
          </span>
          <h1 className="mt-4 text-4xl font-extrabold">{task.title}</h1>
          {task.description && <p className="mt-3 max-w-prose text-lg text-muted">{task.description}</p>}

          <dl className="mt-8 grid grid-cols-[auto_1fr] gap-x-8 gap-y-3 border-t border-line pt-6">
            <dt className="text-muted">Errand</dt>
            <dd className="font-bold">{category?.name ?? task.category}</dd>
            <dt className="text-muted">Where</dt>
            <dd className="font-bold">
              {task.address ? `${task.address}, ` : ""}
              {task.city}
            </dd>
            <dt className="text-muted">Needed by</dt>
            <dd className="font-bold">{when(task.deadline)}</dd>
            <dt className="text-muted">Budget</dt>
            <dd className="font-bold">{rupees(task.budget_paise)}</dd>
            {category && (
              <>
                <dt className="text-muted">Who can take it</dt>
                <dd className="font-bold">
                  {tierName[category.min_trust_tier]}
                  {task.women_runner_only ? ", women only" : ""}
                </dd>
                <dt className="text-muted">Proof to finish</dt>
                <dd className="font-bold">The runner sends {proofName[category.proof_type]}</dd>
              </>
            )}
            {task.raw_request && (
              <>
                <dt className="text-muted">Original message</dt>
                <dd className="italic">&ldquo;{task.raw_request}&rdquo;</dd>
              </>
            )}
          </dl>

          {answers.length > 0 && (
            <>
              <h2 className="mt-8 text-xl font-bold">{category?.name} details</h2>
              <dl className="mt-3 grid grid-cols-[minmax(0,14rem)_1fr] gap-x-8 gap-y-3">
                {answers.map((a) => (
                  <div key={a.key} className="contents">
                    <dt className="text-muted">{a.label}</dt>
                    <dd className="font-bold">{a.shown}</dd>
                  </div>
                ))}
              </dl>
            </>
          )}

          {actions[task.status] && (
            <div className="mt-8 flex flex-wrap gap-3">
              {actions[task.status]!.map((a) => (
                <button
                  key={a.to}
                  disabled={busy}
                  onClick={() => move(a.to, a.who)}
                  className={
                    a.danger
                      ? "rounded-md border-2 border-chili px-4 py-2 font-bold text-chili hover:bg-chili/5 disabled:opacity-60"
                      : "rounded-md bg-ink px-4 py-2 font-bold text-white hover:bg-ink/90 disabled:opacity-60"
                  }
                >
                  {a.label}
                </button>
              ))}
            </div>
          )}
          {error && (
            <div className="mt-4">
              <Notice tone="error">{error}</Notice>
            </div>
          )}
          <p className="mt-4 text-sm text-muted">
            Demo mode: you act as both the customer and the runner until sign-in is added.
          </p>
        </section>

        <aside className="rounded-xl border border-line bg-white p-6">
          <h2 className="mb-6 text-xl font-bold">Progress</h2>
          <RouteTimeline status={task.status} events={task.events} />
        </aside>
      </div>
    </div>
  );
}

"use client";

import Link from "next/link";
import type { Task } from "@/lib/api";
import { distance, rupees, statusLabel, statusTone, when } from "@/lib/format";
import { useCategories } from "@/lib/useCategories";

// One errand in a list: a row, not a card, so long lists stay scannable.
export function TaskRow({ task, action }: { task: Task; action?: React.ReactNode }) {
  const { bySlug } = useCategories();
  const category = bySlug(task.category)?.name ?? "Errand";
  return (
    <li className="flex flex-col gap-3 py-5 sm:flex-row sm:items-center sm:gap-6">
      <div className="min-w-0 flex-1">
        <Link href={`/tasks/${task.id}`} className="font-display text-xl font-bold text-slate hover:text-ink">
          {task.title}
        </Link>
        <p className="mt-1 text-[15px] text-muted">
          {category}, {task.address ? `${task.address}, ` : ""}
          {task.city}. {task.deadline ? `Due ${when(task.deadline)}` : "No deadline"}
          {task.women_runner_only && <>. Woman runner requested</>}
          {task.distance_m !== undefined && <span className="font-bold text-ink">. {distance(task.distance_m)}</span>}
        </p>
      </div>
      <div className="flex items-center gap-4">
        <span className={`rounded-full px-3 py-1 text-sm font-bold ${statusTone[task.status]}`}>
          {statusLabel[task.status]}
        </span>
        <span className="w-20 text-right font-display text-lg font-bold">{rupees(task.budget_paise)}</span>
        {action}
      </div>
    </li>
  );
}

export function Notice({ tone = "info", children }: { tone?: "info" | "error"; children: React.ReactNode }) {
  const style = tone === "error" ? "border-chili/40 bg-chili/5 text-chili" : "border-line bg-white text-muted";
  return <div className={`rounded-lg border px-4 py-3 text-[15px] ${style}`}>{children}</div>;
}

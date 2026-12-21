"use client";

import { useEffect, useState } from "react";
import { api, type Status, type Task } from "@/lib/api";
import { statusLabel } from "@/lib/format";
import { Notice, TaskRow } from "@/components/TaskRow";

const filters: { value: "" | Status; label: string }[] = [
  { value: "", label: "All" },
  { value: "posted", label: statusLabel.posted },
  { value: "accepted", label: statusLabel.accepted },
  { value: "in_progress", label: statusLabel.in_progress },
  { value: "completed", label: statusLabel.completed },
];

export default function TasksPage() {
  const [status, setStatus] = useState<"" | Status>("");
  const [city, setCity] = useState("");
  const [tasks, setTasks] = useState<Task[] | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    setTasks(null);
    setError("");
    const t = setTimeout(() => {
      api
        .listTasks({ status, city: city.trim() })
        .then(setTasks)
        .catch((e: Error) => setError(e.message));
    }, 250); // wait for typing to pause before searching by city
    return () => clearTimeout(t);
  }, [status, city]);

  return (
    <div>
      <h1 className="text-4xl font-extrabold">Errands</h1>

      <div className="mt-6 flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <div role="tablist" aria-label="Filter by status" className="flex flex-wrap gap-2">
          {filters.map((f) => (
            <button
              key={f.label}
              role="tab"
              aria-selected={status === f.value}
              onClick={() => setStatus(f.value)}
              className={`rounded-full border px-4 py-1.5 text-[15px] ${
                status === f.value ? "border-ink bg-ink text-white" : "border-line bg-white hover:border-ink"
              }`}
            >
              {f.label}
            </button>
          ))}
        </div>
        <label className="flex items-center gap-2 text-[15px]">
          <span className="text-muted">City</span>
          <input
            value={city}
            onChange={(e) => setCity(e.target.value)}
            placeholder="Any city"
            className="w-40 rounded-md border border-line bg-white px-3 py-1.5"
          />
        </label>
      </div>

      <div className="mt-4">
        {error && <Notice tone="error">{error}</Notice>}
        {!error && !tasks && <p className="py-6 text-muted">Loading errands…</p>}
        {tasks && tasks.length === 0 && (
          <div className="mt-2">
            <Notice>No errands match these filters. Try another status or clear the city.</Notice>
          </div>
        )}
        {tasks && tasks.length > 0 && (
          <ul className="divide-y divide-line">
            {tasks.map((t) => (
              <TaskRow key={t.id} task={t} />
            ))}
          </ul>
        )}
      </div>
    </div>
  );
}

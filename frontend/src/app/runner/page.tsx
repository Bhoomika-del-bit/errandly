"use client";

import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { api, DEMO_RUNNER_ID, type Runner, type Task } from "@/lib/api";
import { AREAS, runnerTierName } from "@/lib/format";
import { Notice, TaskRow } from "@/components/TaskRow";

const RADII = [2, 5, 10, 25];

export default function RunnerPage() {
  const router = useRouter();
  const [area, setArea] = useState(0);
  const [radius, setRadius] = useState(5);
  const [tasks, setTasks] = useState<Task[] | null>(null);
  const [error, setError] = useState("");
  const [accepting, setAccepting] = useState("");
  const [runners, setRunners] = useState<Runner[]>([]);
  const [runnerId, setRunnerId] = useState(DEMO_RUNNER_ID);

  useEffect(() => {
    api.listRunners().then(setRunners).catch(() => setRunners([]));
  }, []);

  useEffect(() => {
    setTasks(null);
    setError("");
    const spot = AREAS[area];
    // The API returns only errands this runner is allowed to take (trust tier, women-only).
    api
      .nearby(spot.lat, spot.lng, radius, runnerId)
      .then(setTasks)
      .catch((e: Error) => setError(e.message));
  }, [area, radius, runnerId]);

  const runner = runners.find((r) => r.id === runnerId);

  async function accept(id: string) {
    setAccepting(id);
    try {
      await api.updateStatus(id, { status: "accepted", actor_id: runnerId, runner_id: runnerId, note: "Accepted" });
      router.push(`/tasks/${id}`);
    } catch (e) {
      setError((e as Error).message);
      setAccepting("");
    }
  }

  return (
    <div>
      <h1 className="text-4xl font-extrabold">Errands near you</h1>
      <p className="mt-2 text-muted">Open errands sorted by distance. Accept one and it&apos;s yours.</p>

      <div className="mt-6 flex flex-wrap items-end gap-6">
        {runners.length > 0 && (
          <label className="block text-[15px]">
            <span className="text-muted">Signed in as (demo)</span>
            <select
              value={runnerId}
              onChange={(e) => setRunnerId(e.target.value)}
              className="mt-1 block rounded-md border border-line bg-white px-3 py-2"
            >
              {runners.map((r) => (
                <option key={r.id} value={r.id}>
                  {r.name}: {runnerTierName[r.trust_tier]}
                </option>
              ))}
            </select>
          </label>
        )}
        <label className="block text-[15px]">
          <span className="text-muted">You are in</span>
          <select
            value={area}
            onChange={(e) => setArea(Number(e.target.value))}
            className="mt-1 block rounded-md border border-line bg-white px-3 py-2"
          >
            {AREAS.map((a, i) => (
              <option key={a.label} value={i}>
                {a.label}
              </option>
            ))}
          </select>
        </label>
        <fieldset className="text-[15px]">
          <legend className="text-muted">Within</legend>
          <div className="mt-1 flex gap-2">
            {RADII.map((r) => (
              <button
                key={r}
                type="button"
                aria-pressed={radius === r}
                onClick={() => setRadius(r)}
                className={`rounded-full border px-4 py-1.5 ${
                  radius === r ? "border-ink bg-ink text-white" : "border-line bg-white hover:border-ink"
                }`}
              >
                {r} km
              </button>
            ))}
          </div>
        </fieldset>
      </div>

      <div className="mt-6">
        {error && <Notice tone="error">{error}</Notice>}
        {!error && !tasks && <p className="text-muted">Looking for errands…</p>}
        {runner && (
          <p className="mb-4 text-[15px] text-muted">
            {runner.name.split(" ")[0]} is <span className="font-bold text-slate">{runnerTierName[runner.trust_tier]}</span>
            {runner.trust_tier < 2 && ". Errands that need a higher trust level are hidden."}
          </p>
        )}
        {tasks && tasks.length === 0 && (
          <Notice>No open errands this runner can take within {radius} km. Widen the distance or pick another area.</Notice>
        )}
        {tasks && tasks.length > 0 && (
          <ul className="divide-y divide-line">
            {tasks.map((t) => (
              <TaskRow
                key={t.id}
                task={t}
                action={
                  <button
                    onClick={() => accept(t.id)}
                    disabled={accepting !== ""}
                    className="rounded-md bg-ink px-4 py-2 font-bold text-white hover:bg-ink/90 disabled:opacity-60"
                  >
                    {accepting === t.id ? "Accepting…" : "Accept"}
                  </button>
                }
              />
            ))}
          </ul>
        )}
      </div>
    </div>
  );
}

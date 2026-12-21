import type { Status, TaskEvent } from "@/lib/api";
import { STATUS_FLOW, statusLabel, when } from "@/lib/format";

// The errand's progress drawn as a route line: each status is a stop,
// stops already reached are filled, the current one is marked in marigold.
export function RouteTimeline({ status, events }: { status: Status; events: TaskEvent[] }) {
  const reachedAt = new Map<Status, string>();
  for (const e of events) reachedAt.set(e.to_status, e.created_at);

  if (status === "cancelled") {
    const at = reachedAt.get("cancelled");
    return (
      <p className="rounded-lg border border-chili/40 bg-chili/5 px-4 py-3 text-chili">
        This errand was cancelled{at ? ` on ${when(at)}` : ""}.
      </p>
    );
  }

  const currentIndex = STATUS_FLOW.indexOf(status);

  return (
    <ol className="relative">
      {STATUS_FLOW.map((s, i) => {
        const done = i < currentIndex;
        const current = i === currentIndex;
        const last = i === STATUS_FLOW.length - 1;
        return (
          <li key={s} className="relative flex gap-4 pb-8 last:pb-0">
            {!last && (
              <span
                aria-hidden
                className={`absolute left-[11px] top-6 h-full w-[3px] ${i < currentIndex ? "bg-ink" : "bg-line"}`}
              />
            )}
            <span
              aria-hidden
              className={`relative z-10 mt-0.5 h-6 w-6 shrink-0 rounded-full border-[3px] ${
                current
                  ? "border-marigold bg-white ring-4 ring-marigold/30"
                  : done
                    ? "border-ink bg-ink"
                    : "border-line bg-white"
              }`}
            />
            <div>
              <p className={`font-bold ${done || current ? "text-slate" : "text-muted"}`}>
                {statusLabel[s]}
                {current && <span className="sr-only"> (current step)</span>}
              </p>
              <p className="text-sm text-muted">{reachedAt.has(s) ? when(reachedAt.get(s)!) : "Not yet"}</p>
            </div>
          </li>
        );
      })}
    </ol>
  );
}

"use client";

import { useEffect, useState } from "react";
import { api, type Task } from "@/lib/api";
import { Notice, TaskRow } from "./TaskRow";

export function OpenErrands() {
  const [tasks, setTasks] = useState<Task[] | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    api
      .listTasks({ status: "posted" })
      .then((t) => setTasks(t.slice(0, 5)))
      .catch((e: Error) => setError(e.message));
  }, []);

  if (error) return <div className="mt-6"><Notice tone="error">{error}</Notice></div>;
  if (!tasks) return <p className="mt-6 text-muted">Loading errands…</p>;
  if (tasks.length === 0) return <div className="mt-6"><Notice>No open errands right now. Post the first one.</Notice></div>;

  return (
    <ul className="mt-4 divide-y divide-line">
      {tasks.map((t) => (
        <TaskRow key={t.id} task={t} />
      ))}
    </ul>
  );
}

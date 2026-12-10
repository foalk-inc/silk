import { StrictMode, useState } from "react";
import type { FormEvent } from "react";
import { createRoot } from "react-dom/client";

type Task = { id: number; text: string; done: boolean };
type Filter = "all" | "active" | "done";
const filters: Filter[] = ["all", "active", "done"];

function Tasks() {
  const [tasks, setTasks] = useState<Task[]>([
    { id: 1, text: "Delete node_modules", done: true },
    { id: 2, text: "Ship with one binary", done: false },
    { id: 3, text: "Let the browser load packages", done: false },
  ]);
  const [filter, setFilter] = useState<Filter>("all");
  const [draft, setDraft] = useState("");
  const shown = tasks.filter((t) => filter === "all" || (filter === "done") === t.done);
  const left = tasks.filter((t) => !t.done).length;

  const add = (e: FormEvent) => {
    e.preventDefault();
    const text = draft.trim();
    if (!text) return;
    setTasks([...tasks, { id: Date.now(), text, done: false }]);
    setDraft("");
  };
  const toggle = (id: number) =>
    setTasks(tasks.map((t) => (t.id === id ? { ...t, done: !t.done } : t)));
  const remove = (id: number) => setTasks(tasks.filter((t) => t.id !== id));

  return (
    <main className="board">
      <header>
        <h1>Tasks</h1>
        <span className="badge">React 19</span>
      </header>
      <p className="sub">Real React, run as npm publishes it.</p>
      <form onSubmit={add}>
        <input
          type="text"
          aria-label="New task"
          placeholder="Add a task"
          value={draft}
          onChange={(e) => setDraft(e.currentTarget.value)}
        />
        <button type="submit">Add</button>
      </form>
      <div className="filters" role="group" aria-label="Show">
        {filters.map((f) => (
          <button
            key={f}
            type="button"
            aria-pressed={filter === f}
            onClick={() => setFilter(f)}
          >
            {f}
          </button>
        ))}
      </div>
      {shown.length > 0
        ? (
          <ul>
            {shown.map((t) => (
              <li key={t.id} className={t.done ? "done" : ""}>
                <label>
                  <input type="checkbox" checked={t.done} onChange={() => toggle(t.id)} />
                  <span>{t.text}</span>
                </label>
                <button
                  type="button"
                  className="remove"
                  aria-label={`Remove ${t.text}`}
                  onClick={() => remove(t.id)}
                >
                  ×
                </button>
              </li>
            ))}
          </ul>
        )
        : <p className="empty">Nothing here.</p>}
      <footer>
        <span>{left} left</span>
        <span>no bundle</span>
      </footer>
    </main>
  );
}

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <Tasks />
  </StrictMode>,
);

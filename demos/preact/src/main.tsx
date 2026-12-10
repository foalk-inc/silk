import { render } from "preact";
import { useState } from "preact/hooks";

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

  const add = (e: SubmitEvent) => {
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
    <main class="board">
      <header>
        <h1>Tasks</h1>
        <span class="badge">Preact</span>
      </header>
      <p class="sub">Preact, loaded straight from the CDN.</p>
      <form onSubmit={add}>
        <input
          type="text"
          aria-label="New task"
          placeholder="Add a task"
          value={draft}
          onInput={(e) => setDraft(e.currentTarget.value)}
        />
        <button type="submit">Add</button>
      </form>
      <div class="filters" role="group" aria-label="Show">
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
              <li key={t.id} class={t.done ? "done" : ""}>
                <label>
                  <input type="checkbox" checked={t.done} onChange={() => toggle(t.id)} />
                  <span>{t.text}</span>
                </label>
                <button
                  type="button"
                  class="remove"
                  aria-label={`Remove ${t.text}`}
                  onClick={() => remove(t.id)}
                >
                  ×
                </button>
              </li>
            ))}
          </ul>
        )
        : <p class="empty">Nothing here.</p>}
      <footer>
        <span>{left} left</span>
        <span>no bundle</span>
      </footer>
    </main>
  );
}

render(<Tasks />, document.getElementById("root")!);

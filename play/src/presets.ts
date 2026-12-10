import type { Framework } from "./compiler.ts";

export type PresetId = "tasks" | "counter";

export type Preset = {
  id: PresetId;
  label: string;
  files: Record<string, string>;
};

const sharedTaskCSS = `/* Matches udone's mono-dashi palette: black on white, dashi gold highlight. */
:root {
  color-scheme: light dark;
  --bg: #ffffff;
  --panel: #ffffff;
  --line: #e7e7e7;
  --text: #111111;
  --dim: #666666;
  --accent: #111111;
  --highlight: #f7d777;
  --on-accent: #ffffff;
  --shadow: 0 24px 60px -36px rgb(0 0 0 / 0.35);
  font-family: system-ui, -apple-system, "Segoe UI", Roboto, sans-serif;
}

@media (prefers-color-scheme: dark) {
  :root {
    --bg: #0a0a0a;
    --panel: #161616;
    --line: #262626;
    --text: #f2f2f2;
    --dim: #a3a3a3;
    --accent: #f2f2f2;
    --on-accent: #111111;
    --shadow: 0 30px 80px -35px rgb(0 0 0 / 0.8);
  }
}

* { box-sizing: border-box; }

body {
  margin: 0;
  min-height: 100vh;
  display: grid;
  place-items: center;
  padding: 1rem;
  background:
    radial-gradient(40rem 24rem at 80% -10%, color-mix(in srgb, var(--highlight) 22%, transparent), transparent 70%),
    var(--bg);
  color: var(--text);
}

.board {
  width: min(28rem, 100%);
  padding: 1.5rem;
  border: 1px solid var(--line);
  border-radius: 1.25rem;
  background: color-mix(in srgb, var(--panel) 88%, transparent);
  box-shadow: var(--shadow);
}

.board header { display: flex; align-items: baseline; justify-content: space-between; gap: 1rem; }
.board h1 { margin: 0; font-size: 1.25rem; letter-spacing: -0.01em; }
.badge {
  font-size: 0.75rem;
  padding: 0.2rem 0.6rem;
  border-radius: 999px;
  border: 1px solid var(--highlight);
}
.sub { margin: 0.35rem 0 1.25rem; color: var(--dim); font-size: 0.875rem; }
form { display: flex; gap: 0.5rem; }
input[type="text"] {
  flex: 1;
  min-width: 0;
  padding: 0.7rem 0.9rem;
  border-radius: 0.75rem;
  border: 1px solid var(--line);
  background: var(--bg);
  color: var(--text);
  font: inherit;
}
button {
  font: inherit;
  cursor: pointer;
  border: 0;
  border-radius: 0.75rem;
}
form button {
  padding: 0 1.1rem;
  font-weight: 600;
  color: var(--on-accent);
  background: var(--accent);
}
.filters { display: flex; gap: 0.25rem; margin: 1rem 0 0.5rem; padding: 0.25rem; border-radius: 0.75rem; background: var(--bg); }
.filters button { flex: 1; padding: 0.45rem; color: var(--dim); background: transparent; font-size: 0.875rem; }
.filters button[aria-pressed="true"] { color: var(--text); background: var(--panel); box-shadow: inset 0 0 0 1px var(--line); }
ul { list-style: none; margin: 0; padding: 0; }
li {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  padding: 0.7rem 0.25rem;
  border-bottom: 1px solid var(--line);
}
li:last-child { border-bottom: 0; }
li label { flex: 1; display: flex; align-items: center; gap: 0.75rem; cursor: pointer; }
li input { width: 1.1rem; height: 1.1rem; accent-color: var(--accent); }
li.done span { color: var(--dim); text-decoration: line-through; }
li .remove { padding: 0.2rem 0.5rem; color: var(--dim); background: transparent; font-size: 1.1rem; line-height: 1; }
li .remove:hover { color: var(--text); }
.empty { padding: 1.25rem 0; text-align: center; color: var(--dim); font-size: 0.875rem; }
footer { margin-top: 1rem; color: var(--dim); font-size: 0.8rem; display: flex; justify-content: space-between; }
`;

const sharedCounterCSS = `:root {
  color-scheme: light dark;
  --bg: #ffffff;
  --panel: #ffffff;
  --line: #e7e7e7;
  --text: #111111;
  --dim: #666666;
  --accent: #111111;
  --on-accent: #ffffff;
  --highlight: #f7d777;
  font-family: system-ui, -apple-system, "Segoe UI", Roboto, sans-serif;
}

@media (prefers-color-scheme: dark) {
  :root {
    --bg: #0a0a0a;
    --panel: #161616;
    --line: #262626;
    --text: #f2f2f2;
    --dim: #a3a3a3;
    --accent: #f2f2f2;
    --on-accent: #111111;
  }
}

body {
  margin: 0;
  min-height: 100vh;
  display: grid;
  place-items: center;
  background: var(--bg);
  color: var(--text);
}

.card {
  padding: 2rem 2.25rem;
  border: 1px solid var(--line);
  border-radius: 1.25rem;
  background: var(--panel);
  text-align: center;
  min-width: 18rem;
}

.pill {
  display: inline-block;
  font-size: 0.75rem;
  padding: 0.15rem 0.6rem;
  border-radius: 999px;
  border: 1px solid var(--highlight);
}

.count {
  margin: 1rem 0 1.25rem;
  font-size: 3rem;
  font-weight: 800;
  letter-spacing: -0.04em;
}

.actions {
  display: flex;
  gap: 0.5rem;
  justify-content: center;
}

button {
  padding: 0.55rem 1.1rem;
  border-radius: 999px;
  border: 1px solid var(--line);
  background: var(--bg);
  color: var(--text);
  font: inherit;
  font-weight: 600;
  cursor: pointer;
}

button.primary {
  background: var(--accent);
  color: var(--on-accent);
  border-color: transparent;
}
`;

export const presets: Record<Framework, Record<PresetId, Preset>> = {
  react: {
    tasks: {
      id: "tasks",
      label: "Tasks",
      files: {
        "main.tsx": `import { StrictMode, useState } from "react";
import type { FormEvent } from "react";
import { createRoot } from "react-dom/client";
import { TaskItem, type Task } from "./TaskItem.tsx";

type Filter = "all" | "active" | "done";
const filters: Filter[] = ["all", "active", "done"];

function Tasks() {
  const [tasks, setTasks] = useState<Task[]>([
    { id: 1, text: "Delete node_modules", done: true },
    { id: 2, text: "Run React as npm publishes it", done: false },
    { id: 3, text: "Verify with import map hashes", done: false },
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
              <TaskItem key={t.id} task={t} onToggle={toggle} onRemove={remove} />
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
`,
        "TaskItem.tsx": `export type Task = {
  id: number;
  text: string;
  done: boolean;
};

type Props = {
  task: Task;
  onToggle: (id: number) => void;
  onRemove: (id: number) => void;
};

export function TaskItem({ task, onToggle, onRemove }: Props) {
  return (
    <li className={task.done ? "done" : ""}>
      <label>
        <input
          type="checkbox"
          checked={task.done}
          onChange={() => onToggle(task.id)}
        />
        <span>{task.text}</span>
      </label>
      <button
        type="button"
        className="remove"
        aria-label={\`Remove \${task.text}\`}
        onClick={() => onRemove(task.id)}
      >
        ×
      </button>
    </li>
  );
}
`,
        "style.css": sharedTaskCSS,
      },
    },
    counter: {
      id: "counter",
      label: "Counter",
      files: {
        "main.tsx": `import { useState } from "react";
import { createRoot } from "react-dom/client";

function Counter() {
  const [count, setCount] = useState(0);
  return (
    <main className="card">
      <span className="pill">React 19</span>
      <p className="count">{count}</p>
      <div className="actions">
        <button type="button" onClick={() => setCount((n) => n - 1)}>-1</button>
        <button type="button" className="primary" onClick={() => setCount((n) => n + 1)}>+1</button>
      </div>
    </main>
  );
}

createRoot(document.getElementById("root")!).render(<Counter />);
`,
        "style.css": sharedCounterCSS,
      },
    },
  },

  solid: {
    tasks: {
      id: "tasks",
      label: "Tasks",
      files: {
        "main.tsx": `import { render } from "@solidjs/web";
import { createSignal, For, Show } from "solid-js";
import { TaskItem, type Task } from "./TaskItem.tsx";

type Filter = "all" | "active" | "done";
const filters: Filter[] = ["all", "active", "done"];

function Tasks() {
  const [tasks, setTasks] = createSignal<Task[]>([
    { id: 1, text: "Delete node_modules", done: true },
    { id: 2, text: "Compile with Solid's WASM compiler", done: false },
    { id: 3, text: "Load packages from CDN with SRI", done: false },
  ]);
  const [filter, setFilter] = createSignal<Filter>("all");
  const [draft, setDraft] = createSignal("");
  const shown = () => tasks().filter((t) => filter() === "all" || (filter() === "done") === t.done);
  const left = () => tasks().filter((t) => !t.done).length;

  const add = (e: SubmitEvent) => {
    e.preventDefault();
    const text = draft().trim();
    if (!text) return;
    setTasks([...tasks(), { id: Date.now(), text, done: false }]);
    setDraft("");
  };
  const toggle = (id: number) =>
    setTasks(tasks().map((t) => (t.id === id ? { ...t, done: !t.done } : t)));
  const remove = (id: number) => setTasks(tasks().filter((t) => t.id !== id));

  return (
    <main class="board">
      <header>
        <h1>Tasks</h1>
        <span class="badge">Solid 2.0</span>
      </header>
      <p class="sub">Compiled by Solid's own compiler, inside the browser.</p>
      <form onSubmit={add}>
        <input
          type="text"
          aria-label="New task"
          placeholder="Add a task"
          value={draft()}
          onInput={(e) => setDraft(e.currentTarget.value)}
        />
        <button type="submit">Add</button>
      </form>
      <div class="filters" role="group" aria-label="Show">
        <For each={filters}>
          {(f) => (
            <button
              type="button"
              aria-pressed={filter() === f ? "true" : "false"}
              onClick={() => setFilter(f)}
            >
              {f}
            </button>
          )}
        </For>
      </div>
      <Show when={shown().length > 0} fallback={<p class="empty">Nothing here.</p>}>
        <ul>
          <For each={shown()}>
            {(t) => <TaskItem task={t} onToggle={toggle} onRemove={remove} />}
          </For>
        </ul>
      </Show>
      <footer>
        <span>{left()} left</span>
        <span>no bundle</span>
      </footer>
    </main>
  );
}

render(() => <Tasks />, document.getElementById("root")!);
`,
        "TaskItem.tsx": `export type Task = {
  id: number;
  text: string;
  done: boolean;
};

type Props = {
  task: Task;
  onToggle: (id: number) => void;
  onRemove: (id: number) => void;
};

export function TaskItem(props: Props) {
  return (
    <li class={props.task.done ? "done" : ""}>
      <label>
        <input
          type="checkbox"
          checked={props.task.done}
          onChange={() => props.onToggle(props.task.id)}
        />
        <span>{props.task.text}</span>
      </label>
      <button
        type="button"
        class="remove"
        aria-label={\`Remove \${props.task.text}\`}
        onClick={() => props.onRemove(props.task.id)}
      >
        ×
      </button>
    </li>
  );
}
`,
        "style.css": sharedTaskCSS,
      },
    },
    counter: {
      id: "counter",
      label: "Counter",
      files: {
        "main.tsx": `import { render } from "@solidjs/web";
import { createSignal } from "solid-js";

function Counter() {
  const [count, setCount] = createSignal(0);
  return (
    <main class="card">
      <span class="pill">Solid 2.0</span>
      <p class="count">{count()}</p>
      <div class="actions">
        <button type="button" onClick={() => setCount((n) => n - 1)}>-1</button>
        <button type="button" class="primary" onClick={() => setCount((n) => n + 1)}>+1</button>
      </div>
    </main>
  );
}

render(() => <Counter />, document.getElementById("root")!);
`,
        "style.css": sharedCounterCSS,
      },
    },
  },

  preact: {
    tasks: {
      id: "tasks",
      label: "Tasks",
      files: {
        "main.tsx": `import { render } from "preact";
import { useState } from "preact/hooks";
import { TaskItem, type Task } from "./TaskItem.tsx";

type Filter = "all" | "active" | "done";
const filters: Filter[] = ["all", "active", "done"];

function Tasks() {
  const [tasks, setTasks] = useState<Task[]>([
    { id: 1, text: "Delete node_modules", done: true },
    { id: 2, text: "Load Preact straight from CDN", done: false },
    { id: 3, text: "Keep every module unbundled", done: false },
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
              <TaskItem key={t.id} task={t} onToggle={toggle} onRemove={remove} />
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
`,
        "TaskItem.tsx": `export type Task = {
  id: number;
  text: string;
  done: boolean;
};

type Props = {
  task: Task;
  onToggle: (id: number) => void;
  onRemove: (id: number) => void;
};

export function TaskItem({ task, onToggle, onRemove }: Props) {
  return (
    <li class={task.done ? "done" : ""}>
      <label>
        <input
          type="checkbox"
          checked={task.done}
          onChange={() => onToggle(task.id)}
        />
        <span>{task.text}</span>
      </label>
      <button
        type="button"
        class="remove"
        aria-label={\`Remove \${task.text}\`}
        onClick={() => onRemove(task.id)}
      >
        ×
      </button>
    </li>
  );
}
`,
        "style.css": sharedTaskCSS,
      },
    },
    counter: {
      id: "counter",
      label: "Counter",
      files: {
        "main.tsx": `import { render } from "preact";
import { useState } from "preact/hooks";

function Counter() {
  const [count, setCount] = useState(0);
  return (
    <main class="card">
      <span class="pill">Preact</span>
      <p class="count">{count}</p>
      <div class="actions">
        <button type="button" onClick={() => setCount((n) => n - 1)}>-1</button>
        <button type="button" class="primary" onClick={() => setCount((n) => n + 1)}>+1</button>
      </div>
    </main>
  );
}

render(<Counter />, document.getElementById("root")!);
`,
        "style.css": sharedCounterCSS,
      },
    },
  },
};

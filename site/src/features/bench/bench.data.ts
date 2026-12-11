// Copied from the Bench workflow's run of bench/worktree;
// docs.udone.dev/benchmarks has every benchmark graph and links to raw JSON.
export interface Row {
  readonly tool: string;
  readonly warmMs: number;
  readonly bytes: number;
  readonly atOnceMs: number;
}

export interface Bench {
  readonly date: string;
  readonly machine: string;
  readonly worktrees: number;
  readonly rows: readonly Row[];
}

export const bench: Bench = {
  date: "2026-12-11",
  machine: "linux/amd64, 4 cpus",
  worktrees: 10,
  rows: [
    { tool: "udone", warmMs: 252, bytes: 13794, atOnceMs: 1654 },
    { tool: "Vite, npm", warmMs: 1380, bytes: 83122018, atOnceMs: 7462 },
    { tool: "Vite, pnpm", warmMs: 1016, bytes: 2837507, atOnceMs: 5737 },
    { tool: "Vite, Bun", warmMs: 568, bytes: 2805041, atOnceMs: 3144 },
    { tool: "Vite, Deno", warmMs: 569, bytes: 2808576, atOnceMs: 3158 },
  ],
};

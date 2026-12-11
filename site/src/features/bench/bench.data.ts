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
  date: "2026-12-10",
  machine: "linux/amd64, 4 cpus",
  worktrees: 10,
  rows: [
    { tool: "udone", warmMs: 217, bytes: 11281, atOnceMs: 1156 },
    { tool: "Vite, npm", warmMs: 1059, bytes: 83122029, atOnceMs: 5316 },
    { tool: "Vite, pnpm", warmMs: 765, bytes: 2837518, atOnceMs: 4231 },
    { tool: "Vite, Bun", warmMs: 417, bytes: 2805052, atOnceMs: 2419 },
    { tool: "Vite, Deno", warmMs: 448, bytes: 2808587, atOnceMs: 2575 },
  ],
};

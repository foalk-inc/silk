// Copied from the Bench workflow's run of bench/worktree and bench/pageload;
// docs.udone.dev/benchmarks has every number and how it is measured.
export interface Row {
  readonly tool: string;
  readonly warmMs: number;
  readonly coldMs: number;
  readonly bytes: number;
  readonly atOnceMs: number;
}

export interface Bench {
  readonly date: string;
  readonly commit: string;
  readonly machine: string;
  readonly worktrees: number;
  readonly rows: readonly Row[];
  readonly preload: { readonly rttMs: number; readonly plainMs: number; readonly preloadMs: number; readonly change: number };
  readonly build: { readonly udoneMs: number; readonly viteMs: number; readonly rttMs: number; readonly udoneLoadMs: number; readonly viteLoadMs: number };
}

export const bench: Bench = {
  "date": "2026-12-10",
  "commit": "8197852",
  "machine": "linux/amd64, 4 cpus",
  "worktrees": 10,
  "rows": [
    {
      "tool": "udone",
      "warmMs": 182,
      "coldMs": 1708,
      "bytes": 10039,
      "atOnceMs": 911
    },
    {
      "tool": "Vite, npm",
      "warmMs": 930,
      "coldMs": 1192,
      "bytes": 83122031,
      "atOnceMs": 4852
    },
    {
      "tool": "Vite, pnpm",
      "warmMs": 667,
      "coldMs": 1245,
      "bytes": 2837569,
      "atOnceMs": 3453
    },
    {
      "tool": "Vite, Bun",
      "warmMs": 388,
      "coldMs": 534,
      "bytes": 2805054,
      "atOnceMs": 1928
    },
    {
      "tool": "Vite, Deno",
      "warmMs": 386,
      "coldMs": 649,
      "bytes": 2808589,
      "atOnceMs": 1995
    }
  ],
  "preload": {
    "rttMs": 100,
    "plainMs": 1250,
    "preloadMs": 815,
    "change": -34.8
  },
  "build": {"udoneMs": 69, "viteMs": 202, "rttMs": 50, "udoneLoadMs": 304, "viteLoadMs": 210}
};

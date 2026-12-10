// Copied from the Bench workflow's run of bench/worktree, bench/pageload,
// bench/build and bench/footprint; docs.udone.dev/benchmarks has every number
// and how it is measured.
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
  readonly build: {
    readonly udoneMs: number;
    readonly viteMs: number;
    readonly rttMs: number;
    readonly udoneLoadMs: number;
    readonly viteLoadMs: number;
    readonly udoneRepeatMs: number;
    readonly viteRepeatMs: number;
  };
  readonly footprint: {
    readonly udoneToolBytes: number;
    readonly udoneInstallBytes: number;
    readonly viteToolBytes: number;
    readonly viteInstallBytes: number;
  };
}

export const bench: Bench = {
  "date": "2026-12-10",
  "commit": "7fd478b",
  "machine": "linux/amd64, 4 cpus",
  "worktrees": 10,
  "rows": [
    {
      "tool": "udone",
      "warmMs": 217,
      "coldMs": 1841,
      "bytes": 11281,
      "atOnceMs": 1156
    },
    {
      "tool": "Vite, npm",
      "warmMs": 1059,
      "coldMs": 1364,
      "bytes": 83122029,
      "atOnceMs": 5316
    },
    {
      "tool": "Vite, pnpm",
      "warmMs": 765,
      "coldMs": 1358,
      "bytes": 2837518,
      "atOnceMs": 4231
    },
    {
      "tool": "Vite, Bun",
      "warmMs": 417,
      "coldMs": 617,
      "bytes": 2805052,
      "atOnceMs": 2419
    },
    {
      "tool": "Vite, Deno",
      "warmMs": 448,
      "coldMs": 723,
      "bytes": 2808587,
      "atOnceMs": 2575
    }
  ],
  "preload": {
    "rttMs": 100,
    "plainMs": 1118,
    "preloadMs": 605,
    "change": -45.9
  },
  "build": {"udoneMs": 79, "viteMs": 213, "rttMs": 50, "udoneLoadMs": 303, "viteLoadMs": 206, "udoneRepeatMs": 192, "viteRepeatMs": 181},
  "footprint": {"udoneToolBytes": 25771190, "udoneInstallBytes": 8387804, "viteToolBytes": 120177224, "viteInstallBytes": 80300726}
};

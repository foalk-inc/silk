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
  "commit": "7080281",
  "machine": "linux/amd64, 4 cpus",
  "worktrees": 10,
  "rows": [
    {
      "tool": "udone",
      "warmMs": 199,
      "coldMs": 1775,
      "bytes": 12505,
      "atOnceMs": 1025
    },
    {
      "tool": "Vite, npm",
      "warmMs": 974,
      "coldMs": 1265,
      "bytes": 83122018,
      "atOnceMs": 5022
    },
    {
      "tool": "Vite, pnpm",
      "warmMs": 698,
      "coldMs": 1277,
      "bytes": 2837507,
      "atOnceMs": 3719
    },
    {
      "tool": "Vite, Bun",
      "warmMs": 403,
      "coldMs": 565,
      "bytes": 2805041,
      "atOnceMs": 1998
    },
    {
      "tool": "Vite, Deno",
      "warmMs": 411,
      "coldMs": 680,
      "bytes": 2808576,
      "atOnceMs": 2234
    }
  ],
  "preload": {
    "rttMs": 100,
    "plainMs": 929,
    "preloadMs": 501,
    "change": -46.1
  },
  "build": {"udoneMs": 70, "viteMs": 204, "rttMs": 50, "udoneLoadMs": 204, "viteLoadMs": 154, "udoneRepeatMs": 141, "viteRepeatMs": 81},
  "footprint": {"udoneToolBytes": 26294909, "udoneInstallBytes": 9734081, "viteToolBytes": 120177224, "viteInstallBytes": 80300726}
};

// Generated from the -json output of bench/hmr; see the Benchmarks page.
import type { Stats } from "./build.data.ts";

export interface Edit {
  readonly tool: string;
  readonly edit: string;
  readonly runs: number;
  readonly ms: Stats;
  readonly kept: number;
}

export interface HmrReport {
  readonly date: string;
  readonly commit: string;
  readonly browser: string;
  readonly machine: string;
  readonly results: readonly Edit[];
  readonly versions: readonly string[];
}

export const hmr: HmrReport = {
  "date": "2026-12-10",
  "commit": "7fd478b",
  "browser": "Chrome/158.0.8127.88",
  "machine": "linux/amd64, 4 cpus",
  "results": [
    {
      "tool": "udone",
      "edit": "component",
      "runs": 30,
      "ms": {
        "median": 103.35851399999999,
        "p25": 71.06508675,
        "p75": 135.54990025,
        "cv": 30.32156782624666,
        "max": 136.566264
      },
      "kept": 30
    },
    {
      "tool": "udone",
      "edit": "css",
      "runs": 30,
      "ms": {
        "median": 70.81429800000001,
        "p25": 70.66699224999999,
        "p75": 70.9062445,
        "cv": 3.079430032966375,
        "max": 71.066581
      },
      "kept": 30
    },
    {
      "tool": "vite",
      "edit": "component",
      "runs": 30,
      "ms": {
        "median": 22.357398500000002,
        "p25": 22.30898175,
        "p75": 22.4522735,
        "cv": 1.0431646816765314,
        "max": 23.23666
      },
      "kept": 30
    },
    {
      "tool": "vite",
      "edit": "css",
      "runs": 30,
      "ms": {
        "median": 6.258227,
        "p25": 6.23390825,
        "p75": 6.2692155,
        "cv": 6.061303220086797,
        "max": 8.344076
      },
      "kept": 30
    }
  ],
  "versions": [
    "node v22.14.0",
    "vite vite/8.4.2 linux-x64 node-v22.14.0"
  ]
};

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
  "date": "2026-12-11",
  "commit": "35bc950",
  "browser": "Chrome/158.0.8127.88",
  "machine": "linux/amd64, 4 cpus",
  "results": [
    {
      "tool": "udone",
      "edit": "component",
      "runs": 30,
      "ms": {
        "median": 9.9936665,
        "p25": 7.664072,
        "p75": 11.966773250000001,
        "cv": 23.936471799099763,
        "max": 14.039423
      },
      "kept": 30
    },
    {
      "tool": "udone",
      "edit": "css",
      "runs": 30,
      "ms": {
        "median": 6.7007935,
        "p25": 6.42365225,
        "p75": 6.833678,
        "cv": 5.875700293016845,
        "max": 8.429201
      },
      "kept": 30
    },
    {
      "tool": "vite",
      "edit": "component",
      "runs": 30,
      "ms": {
        "median": 23.174961500000002,
        "p25": 22.88381275,
        "p75": 23.633450250000003,
        "cv": 7.919929968115215,
        "max": 28.730057
      },
      "kept": 30
    },
    {
      "tool": "vite",
      "edit": "css",
      "runs": 30,
      "ms": {
        "median": 6.3814615,
        "p25": 6.305841249999999,
        "p75": 6.43494125,
        "cv": 1.3923886198095388,
        "max": 6.54406
      },
      "kept": 30
    }
  ],
  "versions": [
    "node v22.14.0",
    "vite vite/8.4.2 linux-x64 node-v22.14.0"
  ]
};

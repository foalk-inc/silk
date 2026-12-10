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
  "commit": "cf162a9",
  "browser": "Chrome/158.0.8127.88",
  "machine": "linux/amd64, 4 cpus",
  "results": [
    {
      "tool": "udone",
      "edit": "component",
      "runs": 30,
      "ms": {
        "median": 101.695876,
        "p25": 69.8447345,
        "p75": 129.548623,
        "cv": 34.31711493268946,
        "max": 183.1668
      },
      "kept": 0
    },
    {
      "tool": "udone",
      "edit": "css",
      "runs": 30,
      "ms": {
        "median": 70.0971855,
        "p25": 69.92818825,
        "p75": 74.63035325,
        "cv": 16.752149716283,
        "max": 78.417078
      },
      "kept": 30
    },
    {
      "tool": "vite",
      "edit": "component",
      "runs": 30,
      "ms": {
        "median": 22.537004,
        "p25": 22.35104475,
        "p75": 23.050057000000002,
        "cv": 7.31002555068092,
        "max": 28.064674
      },
      "kept": 30
    },
    {
      "tool": "vite",
      "edit": "css",
      "runs": 30,
      "ms": {
        "median": 6.293257,
        "p25": 6.23922225,
        "p75": 6.3580974999999995,
        "cv": 21.445542277757042,
        "max": 13.379053
      },
      "kept": 30
    }
  ],
  "versions": [
    "node v22.14.0",
    "vite vite/8.4.2 linux-x64 node-v22.14.0"
  ]
};

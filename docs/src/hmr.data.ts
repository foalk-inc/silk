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
  "commit": "7080281",
  "browser": "Chrome/158.0.8127.107",
  "machine": "linux/amd64, 4 cpus",
  "results": [
    {
      "tool": "udone",
      "edit": "component",
      "runs": 30,
      "ms": {
        "median": 45.445878500000006,
        "p25": 45.20955925,
        "p75": 45.88273075,
        "cv": 1.6309848961382298,
        "max": 48.178584
      },
      "kept": 30
    },
    {
      "tool": "udone",
      "edit": "css",
      "runs": 30,
      "ms": {
        "median": 11.9363055,
        "p25": 11.8320825,
        "p75": 12.001952,
        "cv": 1.1399738803167103,
        "max": 12.331936
      },
      "kept": 30
    },
    {
      "tool": "vite",
      "edit": "component",
      "runs": 30,
      "ms": {
        "median": 23.2000145,
        "p25": 23.045514,
        "p75": 23.44049,
        "cv": 5.315007732493722,
        "max": 28.091112
      },
      "kept": 30
    },
    {
      "tool": "vite",
      "edit": "css",
      "runs": 30,
      "ms": {
        "median": 6.214952,
        "p25": 6.16452975,
        "p75": 6.3089655,
        "cv": 1.807538866601988,
        "max": 6.534678
      },
      "kept": 30
    }
  ],
  "versions": [
    "node v22.14.0",
    "vite vite/8.4.2 linux-x64 node-v22.14.0"
  ]
};

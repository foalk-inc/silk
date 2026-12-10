// Generated from the -json output of bench/playground; see the Benchmarks page.
export interface PlaygroundStat {
  readonly median: number;
  readonly min: number;
  readonly max: number;
}

export interface PlaygroundEngine {
  readonly name: string;
  readonly coop_coep_required: boolean;
  readonly cold_ms: PlaygroundStat;
  readonly warm_ms: PlaygroundStat;
  readonly edit_ms: PlaygroundStat;
  readonly requests: PlaygroundStat;
  readonly transfer_mb: PlaygroundStat;
  readonly js_heap_mb: PlaygroundStat;
}

export interface PlaygroundReport {
  readonly date: string;
  readonly commit: string;
  readonly browser: string;
  readonly machine: string;
  readonly runs: number;
  readonly edits: number;
  readonly timestamp: string;
  readonly runUrl: string;
  readonly engines: readonly PlaygroundEngine[];
}

export const playgroundRunUrl = "https://github.com/foalk-inc/udone/actions/runs/48645782538";

export const playground: PlaygroundReport = {
  "date": "2026-12-10",
  "commit": "1dec4f8",
  "browser": "Chrome/158.0.8127.88",
  "machine": "linux/amd64, 4 cpus",
  "runs": 5,
  "edits": 5,
  "timestamp": "2026-12-10T20:58:58Z",
  "runUrl": "https://github.com/foalk-inc/udone/actions/runs/48645782538",
  "engines": [
    {
      "name": "udone",
      "coop_coep_required": false,
      "cold_ms": {
        "median": 1063.6,
        "min": 1020.4,
        "max": 1464.6
      },
      "warm_ms": {
        "median": 513.2,
        "min": 495.8,
        "max": 560.2
      },
      "edit_ms": {
        "median": 104.6,
        "min": 51.5,
        "max": 151.2
      },
      "requests": {
        "median": 22,
        "min": 20,
        "max": 22
      },
      "transfer_mb": {
        "median": 3.8,
        "min": 3.8,
        "max": 3.8
      },
      "js_heap_mb": {
        "median": 1,
        "min": 1,
        "max": 1
      }
    },
    {
      "name": "udone-solid",
      "coop_coep_required": false,
      "cold_ms": {
        "median": 1199.4,
        "min": 1152,
        "max": 1550.1
      },
      "warm_ms": {
        "median": 547.7,
        "min": 510,
        "max": 554
      },
      "edit_ms": {
        "median": 123.9,
        "min": 61.5,
        "max": 174
      },
      "requests": {
        "median": 56,
        "min": 55,
        "max": 56
      },
      "transfer_mb": {
        "median": 5.2,
        "min": 5.2,
        "max": 5.2
      },
      "js_heap_mb": {
        "median": 1,
        "min": 1,
        "max": 1
      }
    },
    {
      "name": "webcontainer",
      "coop_coep_required": true,
      "cold_ms": {
        "median": 10901.4,
        "min": 10528.8,
        "max": 13850.1
      },
      "warm_ms": {
        "median": 9535,
        "min": 9352.1,
        "max": 9881.5
      },
      "edit_ms": {
        "median": 113.8,
        "min": 100.6,
        "max": 155.4
      },
      "requests": {
        "median": 259,
        "min": 256,
        "max": 270
      },
      "transfer_mb": {
        "median": 26.1,
        "min": 25.4,
        "max": 26.1
      },
      "js_heap_mb": {
        "median": 1.3,
        "min": 1.3,
        "max": 1.4
      }
    },
    {
      "name": "sandpack",
      "coop_coep_required": false,
      "cold_ms": {
        "median": 1186.6,
        "min": 991.4,
        "max": 2222.8
      },
      "warm_ms": {
        "median": 580.1,
        "min": 575.8,
        "max": 594.6
      },
      "edit_ms": {
        "median": 65.9,
        "min": 64.9,
        "max": 70
      },
      "requests": {
        "median": 39,
        "min": 39,
        "max": 39
      },
      "transfer_mb": {
        "median": 2.9,
        "min": 2.9,
        "max": 2.9
      },
      "js_heap_mb": {
        "median": 1.6,
        "min": 1.6,
        "max": 1.7
      }
    }
  ]
};

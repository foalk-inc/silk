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

export const playground: PlaygroundReport = {
  "date": "2026-12-11",
  "commit": "35bc950",
  "browser": "Chrome/158.0.8127.88",
  "machine": "linux/amd64, 4 cpus",
  "runs": 5,
  "edits": 5,
  "timestamp": "2026-12-11T09:36:37Z",
  "runUrl": "https://github.com/foalk-inc/udone/actions/runs/48750231887",
  "engines": [
    {
      "name": "udone",
      "coop_coep_required": false,
      "cold_ms": {
        "median": 1268.9,
        "min": 1224.6,
        "max": 1653.5
      },
      "warm_ms": {
        "median": 630.7,
        "min": 615,
        "max": 848.3
      },
      "edit_ms": {
        "median": 124.9,
        "min": 63.1,
        "max": 222.7
      },
      "requests": {
        "median": 21,
        "min": 15,
        "max": 23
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
        "median": 1444.9,
        "min": 1427.7,
        "max": 1583.7
      },
      "warm_ms": {
        "median": 689.8,
        "min": 682.7,
        "max": 726
      },
      "edit_ms": {
        "median": 170.7,
        "min": 117,
        "max": 225.8
      },
      "requests": {
        "median": 55,
        "min": 53,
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
        "median": 12642.1,
        "min": 12503.6,
        "max": 14989.4
      },
      "warm_ms": {
        "median": 11817.2,
        "min": 11690.6,
        "max": 12175.5
      },
      "edit_ms": {
        "median": 141.8,
        "min": 106.9,
        "max": 234.3
      },
      "requests": {
        "median": 258,
        "min": 256,
        "max": 259
      },
      "transfer_mb": {
        "median": 25.4,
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
        "median": 1223.4,
        "min": 1160.4,
        "max": 1247.7
      },
      "warm_ms": {
        "median": 740.2,
        "min": 720.2,
        "max": 758.8
      },
      "edit_ms": {
        "median": 67.5,
        "min": 66.4,
        "max": 72.5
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
        "max": 1.6
      }
    }
  ]
};

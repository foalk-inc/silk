// Generated from the -json output of bench/build; see the Benchmarks page.
export interface Stats {
  readonly median: number;
  readonly p25: number;
  readonly p75: number;
  readonly cv: number;
  readonly max: number;
}

export interface Metric {
  readonly name: string;
  readonly unit: string;
  readonly a: Stats;
  readonly b: Stats;
  readonly change: number;
  readonly low: number;
  readonly high: number;
}

export interface PageLoad {
  readonly browser: string;
  readonly protocol: string;
  readonly rttMs: number;
  readonly mbps: number;
  readonly runs: number;
  readonly a: string;
  readonly b: string;
  readonly stalled: Readonly<Record<string, number>>;
  readonly metrics: readonly Metric[];
}

export interface Build {
  readonly tool: string;
  readonly runs: number;
  readonly medianMs: number;
  readonly cv: number;
  readonly files: number;
  readonly bytes: number;
}

export interface BuildReport {
  readonly date: string;
  readonly commit: string;
  readonly machine: string;
  readonly builds: readonly Build[];
  readonly pageLoads: readonly PageLoad[];
  readonly versions: readonly string[];
}

export const build: BuildReport = {
  "date": "2026-12-10",
  "commit": "9737d1d",
  "machine": "linux/amd64, 4 cpus",
  "builds": [
    {
      "tool": "vite",
      "runs": 10,
      "medianMs": 176.728542,
      "cv": 1.843033540534094,
      "files": 3,
      "bytes": 219706
    },
    {
      "tool": "udone",
      "runs": 10,
      "medianMs": 61.725796,
      "cv": 1.600056711900579,
      "files": 8,
      "bytes": 10581
    }
  ],
  "pageLoads": [
    {
      "date": "2026-12-10",
      "browser": "Chrome/158.0.8127.88",
      "protocol": "h2",
      "rttMs": 50,
      "mbps": 20,
      "runs": 40,
      "a": "vite",
      "b": "udone",
      "stalled": {},
      "metrics": [
        {
          "name": "ready",
          "unit": "ms",
          "a": {
            "median": 205.44999999998254,
            "p25": 203.0499999999738,
            "p75": 208.17500000001746,
            "cv": 3.0990626185500676,
            "max": 232.29999999998836
          },
          "b": {
            "median": 297.8500000000058,
            "p25": 296.824999999968,
            "p75": 300.1749999999738,
            "cv": 1.2677637228786136,
            "max": 309
          },
          "change": 44.974446337323506,
          "low": 43.85495254319025,
          "high": 46.14261377463929
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 216,
            "p25": 216,
            "p75": 220,
            "cv": 3.060487658699257,
            "max": 240
          },
          "b": {
            "median": 312,
            "p25": 308,
            "p75": 316,
            "cv": 1.9485063312899251,
            "max": 332
          },
          "change": 44.44444444444444,
          "low": 41.666666666666664,
          "high": 44.44444444444444
        },
        {
          "name": "requests",
          "unit": "",
          "a": {
            "median": 3,
            "p25": 3,
            "p75": 3,
            "cv": 0,
            "max": 3
          },
          "b": {
            "median": 18,
            "p25": 18,
            "p75": 18,
            "cv": 0,
            "max": 18
          },
          "change": 500,
          "low": 500,
          "high": 500
        },
        {
          "name": "transferred",
          "unit": "kB",
          "a": {
            "median": 69.263,
            "p25": 69.263,
            "p75": 69.263,
            "cv": 6.233584457787688e-14,
            "max": 69.263
          },
          "b": {
            "median": 133.204,
            "p25": 133.204,
            "p75": 133.204,
            "cv": 0,
            "max": 133.204
          },
          "change": 92.31624388201493,
          "low": 92.31624388201493,
          "high": 92.31624388201493
        },
        {
          "name": "roundTrips",
          "unit": "",
          "a": {
            "median": 1,
            "p25": 1,
            "p75": 1,
            "cv": 0,
            "max": 1
          },
          "b": {
            "median": 2,
            "p25": 2,
            "p75": 2,
            "cv": 0,
            "max": 2
          },
          "change": 100,
          "low": 100,
          "high": 100
        }
      ]
    },
    {
      "date": "2026-12-10",
      "browser": "Chrome/158.0.8127.88",
      "protocol": "h2",
      "rttMs": 100,
      "mbps": 20,
      "runs": 40,
      "a": "vite",
      "b": "udone",
      "stalled": {},
      "metrics": [
        {
          "name": "ready",
          "unit": "ms",
          "a": {
            "median": 352.6499999999942,
            "p25": 351.4499999999971,
            "p75": 354.2250000000058,
            "cv": 0.9968858155999762,
            "max": 364.70000000006985
          },
          "b": {
            "median": 494.54999999998836,
            "p25": 493.4750000000058,
            "p75": 497.34999999999127,
            "cv": 0.8780697947697654,
            "max": 510.20000000001164
          },
          "change": 40.23819651212151,
          "low": 39.926272508149914,
          "high": 40.76279597334556
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 368,
            "p25": 363,
            "p75": 368,
            "cv": 1.2619678015073788,
            "max": 376
          },
          "b": {
            "median": 512,
            "p25": 508,
            "p75": 512,
            "cv": 1.1789704819249502,
            "max": 528
          },
          "change": 39.130434782608695,
          "low": 38.04347826086956,
          "high": 40.21739130434783
        },
        {
          "name": "requests",
          "unit": "",
          "a": {
            "median": 3,
            "p25": 3,
            "p75": 3,
            "cv": 0,
            "max": 3
          },
          "b": {
            "median": 18,
            "p25": 18,
            "p75": 18,
            "cv": 0,
            "max": 18
          },
          "change": 500,
          "low": 500,
          "high": 500
        },
        {
          "name": "transferred",
          "unit": "kB",
          "a": {
            "median": 69.263,
            "p25": 69.263,
            "p75": 69.263,
            "cv": 6.233584457787688e-14,
            "max": 69.263
          },
          "b": {
            "median": 133.204,
            "p25": 133.204,
            "p75": 133.204,
            "cv": 0,
            "max": 133.204
          },
          "change": 92.31624388201493,
          "low": 92.31624388201493,
          "high": 92.31624388201493
        },
        {
          "name": "roundTrips",
          "unit": "",
          "a": {
            "median": 1,
            "p25": 1,
            "p75": 1,
            "cv": 0,
            "max": 1
          },
          "b": {
            "median": 2,
            "p25": 2,
            "p75": 2,
            "cv": 0,
            "max": 2
          },
          "change": 100,
          "low": 100,
          "high": 100
        }
      ]
    },
    {
      "date": "2026-12-10",
      "browser": "Chrome/158.0.8127.88",
      "protocol": "http/1.1",
      "rttMs": 100,
      "mbps": 20,
      "runs": 40,
      "a": "vite",
      "b": "udone",
      "stalled": {},
      "metrics": [
        {
          "name": "ready",
          "unit": "ms",
          "a": {
            "median": 352.3500000000349,
            "p25": 350.8500000000349,
            "p75": 354.0249999999942,
            "cv": 0.6911100646802794,
            "max": 358.39999999990687
          },
          "b": {
            "median": 642.1499999999651,
            "p25": 640.5,
            "p75": 643.4750000000058,
            "cv": 0.5722562706805399,
            "max": 659.5999999999767
          },
          "change": 82.24776500635772,
          "low": 81.6801475805189,
          "high": 82.71604938267853
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 364,
            "p25": 360,
            "p75": 368,
            "cv": 1.5085042344047357,
            "max": 376
          },
          "b": {
            "median": 656,
            "p25": 652,
            "p75": 657,
            "cv": 0.7885182421307201,
            "max": 672
          },
          "change": 80.21978021978022,
          "low": 79.12087912087912,
          "high": 81.31868131868131
        },
        {
          "name": "requests",
          "unit": "",
          "a": {
            "median": 3,
            "p25": 3,
            "p75": 3,
            "cv": 0,
            "max": 3
          },
          "b": {
            "median": 18,
            "p25": 18,
            "p75": 18,
            "cv": 0,
            "max": 18
          },
          "change": 500,
          "low": 500,
          "high": 500
        },
        {
          "name": "transferred",
          "unit": "kB",
          "a": {
            "median": 69.263,
            "p25": 69.263,
            "p75": 69.263,
            "cv": 6.233584457787688e-14,
            "max": 69.263
          },
          "b": {
            "median": 133.204,
            "p25": 133.204,
            "p75": 133.204,
            "cv": 0,
            "max": 133.204
          },
          "change": 92.31624388201493,
          "low": 92.31624388201493,
          "high": 92.31624388201493
        },
        {
          "name": "roundTrips",
          "unit": "",
          "a": {
            "median": 1,
            "p25": 1,
            "p75": 1,
            "cv": 0,
            "max": 1
          },
          "b": {
            "median": 2,
            "p25": 2,
            "p75": 2,
            "cv": 0,
            "max": 2
          },
          "change": 100,
          "low": 100,
          "high": 100
        }
      ]
    },
    {
      "date": "2026-12-10",
      "browser": "Chrome/158.0.8127.88",
      "protocol": "h2",
      "rttMs": 0,
      "mbps": 0,
      "runs": 40,
      "a": "vite",
      "b": "udone",
      "stalled": {},
      "metrics": [
        {
          "name": "ready",
          "unit": "ms",
          "a": {
            "median": 46.449999999953434,
            "p25": 44,
            "p75": 49.824999999953434,
            "cv": 8.866681697217086,
            "max": 59.09999999997672
          },
          "b": {
            "median": 93.70000000001164,
            "p25": 87.5,
            "p75": 98.32500000004075,
            "cv": 10.689742346922094,
            "max": 137.59999999997672
          },
          "change": 101.72228202390866,
          "low": 92.57265877308905,
          "high": 107.42734122715845
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 56,
            "p25": 56,
            "p75": 61,
            "cv": 8.421656456856736,
            "max": 68
          },
          "b": {
            "median": 108,
            "p25": 100,
            "p75": 113,
            "cv": 10.188561892749416,
            "max": 148
          },
          "change": 92.85714285714286,
          "low": 82.14285714285714,
          "high": 100
        },
        {
          "name": "requests",
          "unit": "",
          "a": {
            "median": 3,
            "p25": 3,
            "p75": 3,
            "cv": 0,
            "max": 3
          },
          "b": {
            "median": 18,
            "p25": 18,
            "p75": 18,
            "cv": 0,
            "max": 18
          },
          "change": 500,
          "low": 500,
          "high": 500
        },
        {
          "name": "transferred",
          "unit": "kB",
          "a": {
            "median": 69.263,
            "p25": 69.263,
            "p75": 69.263,
            "cv": 6.233584457787688e-14,
            "max": 69.263
          },
          "b": {
            "median": 133.204,
            "p25": 133.204,
            "p75": 133.204,
            "cv": 0,
            "max": 133.204
          },
          "change": 92.31624388201493,
          "low": 92.31624388201493,
          "high": 92.31624388201493
        },
        {
          "name": "roundTrips",
          "unit": "",
          "a": {
            "median": 2,
            "p25": 2,
            "p75": 2,
            "cv": 0,
            "max": 2
          },
          "b": {
            "median": 10,
            "p25": 9,
            "p75": 11,
            "cv": 17.62607274107247,
            "max": 14
          },
          "change": 400,
          "low": 350,
          "high": 450
        }
      ]
    }
  ],
  "versions": [
    "node v22.14.0",
    "vite vite/8.4.2 linux-x64 node-v22.14.0"
  ]
};

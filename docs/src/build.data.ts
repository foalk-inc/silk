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
  readonly date: string;
  readonly browser: string;
  readonly protocol: string;
  readonly rttMs: number;
  readonly mbps: number;
  readonly repeat?: boolean; // a returning visit, with the cache of a first one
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
  readonly modules?: number;
  readonly builds: readonly Build[];
  readonly pageLoads: readonly PageLoad[];
  readonly versions: readonly string[];
}

export const build: BuildReport = {
  "date": "2026-12-10",
  "commit": "7fd478b",
  "machine": "linux/amd64, 4 cpus",
  "modules": 0,
  "builds": [
    {
      "tool": "vite",
      "runs": 10,
      "medianMs": 212.73299450000002,
      "cv": 1.5720478199919052,
      "files": 3,
      "bytes": 219706
    },
    {
      "tool": "udone",
      "runs": 10,
      "medianMs": 78.6730365,
      "cv": 0.9198819398446294,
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
            "median": 205.95000000001164,
            "p25": 204.32500000004075,
            "p75": 207.09999999997672,
            "cv": 1.3869225549600264,
            "max": 216
          },
          "b": {
            "median": 303,
            "p25": 300.8750000000291,
            "p75": 305,
            "cv": 1.054555941540132,
            "max": 309
          },
          "change": 47.12308812817814,
          "low": 46.4675892206594,
          "high": 47.87569798496205
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 216,
            "p25": 216,
            "p75": 220,
            "cv": 2.0336190740632674,
            "max": 232
          },
          "b": {
            "median": 320,
            "p25": 312,
            "p75": 320,
            "cv": 1.7015925120432454,
            "max": 324
          },
          "change": 48.148148148148145,
          "low": 45.370370370370374,
          "high": 48.148148148148145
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
            "median": 353.70000000001164,
            "p25": 352.80000000004657,
            "p75": 354.6500000000524,
            "cv": 0.5537692002816628,
            "max": 361.39999999990687
          },
          "b": {
            "median": 498.9999999999418,
            "p25": 497.69999999995343,
            "p75": 501.5250000000233,
            "cv": 0.599384479281078,
            "max": 507.69999999995343
          },
          "change": 41.08001130899784,
          "low": 40.79693242857518,
          "high": 41.659951936677096
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 364,
            "p25": 364,
            "p75": 368,
            "cv": 1.4210771567059393,
            "max": 388
          },
          "b": {
            "median": 516,
            "p25": 512,
            "p75": 516,
            "cv": 0.8632897049779671,
            "max": 524
          },
          "change": 41.75824175824176,
          "low": 39.56043956043956,
          "high": 41.75824175824176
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
            "median": 354.1500000000233,
            "p25": 352.95000000001164,
            "p75": 356.04999999998836,
            "cv": 0.6015524411905474,
            "max": 359.69999999995343
          },
          "b": {
            "median": 646.0999999999767,
            "p25": 643.8750000000291,
            "p75": 647.625,
            "cv": 0.4740235672796864,
            "max": 653.5999999999767
          },
          "change": 82.4368205562429,
          "low": 81.87208809826136,
          "high": 82.74742340815166
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 368,
            "p25": 368,
            "p75": 372,
            "cv": 1.1493905643813924,
            "max": 376
          },
          "b": {
            "median": 660,
            "p25": 656,
            "p75": 664,
            "cv": 0.7670402735708082,
            "max": 668
          },
          "change": 79.34782608695652,
          "low": 77.17391304347827,
          "high": 79.8913043478261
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
            "median": 52.54999999998836,
            "p25": 49.25000000005821,
            "p75": 55.199999999953434,
            "cv": 9.803320404075983,
            "max": 64.30000000004657
          },
          "b": {
            "median": 101.75,
            "p25": 99.20000000004075,
            "p75": 105.67499999998836,
            "cv": 5.89994165089135,
            "max": 115.80000000004657
          },
          "change": 93.62511893439114,
          "low": 89.72407231214514,
          "high": 98.47764034255273
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 64,
            "p25": 60,
            "p75": 68,
            "cv": 9.537902232927205,
            "max": 76
          },
          "b": {
            "median": 116,
            "p25": 112,
            "p75": 120,
            "cv": 6.206288979208296,
            "max": 136
          },
          "change": 81.25,
          "low": 75,
          "high": 81.25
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
            "median": 13,
            "p25": 11.75,
            "p75": 14,
            "cv": 14.388337591945396,
            "max": 17
          },
          "change": 550,
          "low": 500,
          "high": 600
        }
      ]
    },
    {
      "date": "2026-12-10",
      "browser": "Chrome/158.0.8127.88",
      "protocol": "h2",
      "rttMs": 50,
      "mbps": 20,
      "repeat": true,
      "runs": 40,
      "a": "vite",
      "b": "udone",
      "stalled": {},
      "metrics": [
        {
          "name": "ready",
          "unit": "ms",
          "a": {
            "median": 181.34999999997672,
            "p25": 180.5,
            "p75": 182.19999999995343,
            "cv": 0.755419282071938,
            "max": 184.59999999997672
          },
          "b": {
            "median": 192.35000000003492,
            "p25": 191.30000000001746,
            "p75": 193.82500000001164,
            "cv": 1.0607438976989827,
            "max": 200.40000000002328
          },
          "change": 6.065618968877651,
          "low": 5.652054039183636,
          "high": 6.479183898539569
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 192,
            "p25": 188,
            "p75": 192,
            "cv": 1.9246838531044157,
            "max": 200
          },
          "b": {
            "median": 204,
            "p25": 200,
            "p75": 208,
            "cv": 2.543515397650503,
            "max": 216
          },
          "change": 6.25,
          "low": 6.25,
          "high": 9.375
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
            "median": 0.9,
            "p25": 0.9,
            "p75": 0.9,
            "cv": 8.745073269960192e-14,
            "max": 0.9
          },
          "b": {
            "median": 2.4,
            "p25": 2.4,
            "p75": 2.4,
            "cv": 5.6218328164029713e-14,
            "max": 2.4
          },
          "change": 166.66666666666666,
          "low": 166.66666666666666,
          "high": 166.66666666666666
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
    }
  ],
  "versions": [
    "node v22.14.0",
    "vite vite/8.4.2 linux-x64 node-v22.14.0"
  ]
};

export const buildLarge: BuildReport = {
  "date": "2026-12-10",
  "commit": "7fd478b",
  "machine": "linux/amd64, 4 cpus",
  "modules": 1000,
  "builds": [
    {
      "tool": "vite",
      "runs": 5,
      "medianMs": 288.00878,
      "cv": 0.9185501526452928,
      "files": 3,
      "bytes": 421799
    },
    {
      "tool": "udone",
      "runs": 5,
      "medianMs": 883.814257,
      "cv": 5.5907397241282135,
      "files": 1007,
      "bytes": 348169
    }
  ],
  "pageLoads": [
    {
      "date": "2026-12-10",
      "browser": "Chrome/158.0.8127.88",
      "protocol": "h2",
      "rttMs": 50,
      "mbps": 20,
      "runs": 20,
      "a": "vite",
      "b": "udone",
      "stalled": {
        "udone": 1
      },
      "metrics": [
        {
          "name": "ready",
          "unit": "ms",
          "a": {
            "median": 244.5,
            "p25": 242.3750000000291,
            "p75": 246.67499999995925,
            "cv": 1.47358527874505,
            "max": 251.70000000006985
          },
          "b": {
            "median": 1171.7000000000698,
            "p25": 1160.7999999999884,
            "p75": 1180.649999999965,
            "cv": 1.8541459739519581,
            "max": 1236
          },
          "change": 379.22290388550914,
          "low": 375.05061349693204,
          "high": 380.879345603272
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 278,
            "p25": 275,
            "p75": 284,
            "cv": 2.148581643382054,
            "max": 288
          },
          "b": {
            "median": 1208,
            "p25": 1198,
            "p75": 1216,
            "cv": 1.8078856000915888,
            "max": 1272
          },
          "change": 334.53237410071944,
          "low": 330.9352517985611,
          "high": 336.6906474820144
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
            "median": 1017,
            "p25": 1017,
            "p75": 1017,
            "cv": 0,
            "max": 1017
          },
          "change": 33800,
          "low": 33800,
          "high": 33800
        },
        {
          "name": "transferred",
          "unit": "kB",
          "a": {
            "median": 80.8,
            "p25": 80.8,
            "p75": 80.8,
            "cv": 1.8044590720822395e-14,
            "max": 80.8
          },
          "b": {
            "median": 662.211,
            "p25": 662.211,
            "p75": 662.211,
            "cv": 1.7638203291810607e-14,
            "max": 662.211
          },
          "change": 719.5680693069307,
          "low": 719.5680693069307,
          "high": 719.5680693069307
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
      "runs": 20,
      "a": "vite",
      "b": "udone",
      "stalled": {},
      "metrics": [
        {
          "name": "ready",
          "unit": "ms",
          "a": {
            "median": 385.7499999999418,
            "p25": 383.32500000004075,
            "p75": 388,
            "cv": 1.1120585682455082,
            "max": 398.10000000009313
          },
          "b": {
            "median": 1339.4500000000698,
            "p25": 1331.9750000000931,
            "p75": 1346.6749999999302,
            "cv": 0.8216572902340613,
            "max": 1357.5
          },
          "change": 247.23266364232586,
          "low": 245.36616979914479,
          "high": 248.91769280624715
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 416,
            "p25": 412,
            "p75": 420,
            "cv": 1.390317553671273,
            "max": 432
          },
          "b": {
            "median": 1374,
            "p25": 1360,
            "p75": 1384,
            "cv": 0.9654822489487123,
            "max": 1396
          },
          "change": 230.28846153846155,
          "low": 227.40384615384616,
          "high": 232.21153846153845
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
            "median": 1017,
            "p25": 1017,
            "p75": 1017,
            "cv": 0,
            "max": 1017
          },
          "change": 33800,
          "low": 33800,
          "high": 33800
        },
        {
          "name": "transferred",
          "unit": "kB",
          "a": {
            "median": 80.8,
            "p25": 80.8,
            "p75": 80.8,
            "cv": 1.8044590720822395e-14,
            "max": 80.8
          },
          "b": {
            "median": 662.211,
            "p25": 662.211,
            "p75": 662.211,
            "cv": 1.761375670585296e-14,
            "max": 662.211
          },
          "change": 719.5680693069307,
          "low": 719.5680693069307,
          "high": 719.5680693069307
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
      "runs": 20,
      "a": "vite",
      "b": "udone",
      "stalled": {
        "udone": 20
      },
      "metrics": []
    },
    {
      "date": "2026-12-10",
      "browser": "Chrome/158.0.8127.88",
      "protocol": "h2",
      "rttMs": 0,
      "mbps": 0,
      "runs": 20,
      "a": "vite",
      "b": "udone",
      "stalled": {},
      "metrics": [
        {
          "name": "ready",
          "unit": "ms",
          "a": {
            "median": 91.95000000006985,
            "p25": 89.69999999995343,
            "p75": 93.52499999996508,
            "cv": 4.632127022199379,
            "max": 101.19999999995343
          },
          "b": {
            "median": 979.8499999999767,
            "p25": 963.675000000163,
            "p75": 996.9999999999418,
            "cv": 2.584355048809658,
            "max": 1035.1000000000931
          },
          "change": 965.6334964646355,
          "low": 952.8004350184095,
          "high": 982.4904839578287
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 124,
            "p25": 124,
            "p75": 128,
            "cv": 4.184373791922207,
            "max": 136
          },
          "b": {
            "median": 1006,
            "p25": 992,
            "p75": 1028,
            "cv": 2.459779675046457,
            "max": 1060
          },
          "change": 711.2903225806451,
          "low": 700,
          "high": 725.8064516129032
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
            "median": 1017,
            "p25": 1017,
            "p75": 1017,
            "cv": 0,
            "max": 1017
          },
          "change": 33800,
          "low": 33800,
          "high": 33800
        },
        {
          "name": "transferred",
          "unit": "kB",
          "a": {
            "median": 80.8,
            "p25": 80.8,
            "p75": 80.8,
            "cv": 1.8044590720822395e-14,
            "max": 80.8
          },
          "b": {
            "median": 662.211,
            "p25": 662.211,
            "p75": 662.211,
            "cv": 1.761375670585296e-14,
            "max": 662.211
          },
          "change": 719.5680693069307,
          "low": 719.5680693069307,
          "high": 719.5680693069307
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
            "median": 487,
            "p25": 459,
            "p75": 499,
            "cv": 5.226555371680484,
            "max": 510
          },
          "change": 24250,
          "low": 23175,
          "high": 24775
        }
      ]
    },
    {
      "date": "2026-12-10",
      "browser": "Chrome/158.0.8127.88",
      "protocol": "h2",
      "rttMs": 50,
      "mbps": 20,
      "repeat": true,
      "runs": 20,
      "a": "vite",
      "b": "udone",
      "stalled": {},
      "metrics": [
        {
          "name": "ready",
          "unit": "ms",
          "a": {
            "median": 206.95000000006985,
            "p25": 206.19999999995343,
            "p75": 207.70000000001164,
            "cv": 0.7195537595116015,
            "max": 209.60000000009313
          },
          "b": {
            "median": 1001.8999999999069,
            "p25": 996.0749999998952,
            "p75": 1007.6499999999651,
            "cv": 1.091935565932906,
            "max": 1027.8999999999069
          },
          "change": 384.12660062796266,
          "low": 382.36228557600793,
          "high": 386.1814447932766
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 232,
            "p25": 232,
            "p75": 236,
            "cv": 1.1764909429259578,
            "max": 240
          },
          "b": {
            "median": 1036,
            "p25": 1031,
            "p75": 1045,
            "cv": 1.302321598584382,
            "max": 1060
          },
          "change": 346.55172413793105,
          "low": 343.1034482758621,
          "high": 348.2758620689655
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
            "median": 1017,
            "p25": 1017,
            "p75": 1017,
            "cv": 0,
            "max": 1017
          },
          "change": 33800,
          "low": 33800,
          "high": 33800
        },
        {
          "name": "transferred",
          "unit": "kB",
          "a": {
            "median": 0.9,
            "p25": 0.9,
            "p75": 0.9,
            "cv": 0,
            "max": 0.9
          },
          "b": {
            "median": 302.1,
            "p25": 302.1,
            "p75": 302.1,
            "cv": 1.9304904736742122e-14,
            "max": 302.1
          },
          "change": 33466.66666666667,
          "low": 33466.66666666667,
          "high": 33466.66666666667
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
    }
  ],
  "versions": [
    "node v22.14.0",
    "vite vite/8.4.2 linux-x64 node-v22.14.0"
  ]
};

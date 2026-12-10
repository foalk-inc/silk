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
  readonly modules?: number;
  readonly builds: readonly Build[];
  readonly pageLoads: readonly PageLoad[];
  readonly versions: readonly string[];
}

export const build: BuildReport = {
  "date": "2026-12-10",
  "commit": "cf162a9",
  "machine": "linux/amd64, 4 cpus",
  "modules": 0,
  "builds": [
    {
      "tool": "vite",
      "runs": 10,
      "medianMs": 201.6255215,
      "cv": 4.276483471175894,
      "files": 3,
      "bytes": 219706
    },
    {
      "tool": "udone",
      "runs": 10,
      "medianMs": 68.8496105,
      "cv": 1.7468993795644308,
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
            "median": 209.80000000001746,
            "p25": 208.37500000001455,
            "p75": 211.47500000002037,
            "cv": 1.5562683951681602,
            "max": 222.70000000001164
          },
          "b": {
            "median": 303.95000000001164,
            "p25": 301.45000000001164,
            "p75": 306.32500000004075,
            "cv": 1.2590118985393104,
            "max": 313.79999999998836
          },
          "change": 44.87607244994582,
          "low": 43.80362249762423,
          "high": 46.02001906576755
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 220,
            "p25": 220,
            "p75": 224,
            "cv": 1.999299591654697,
            "max": 232
          },
          "b": {
            "median": 320,
            "p25": 312,
            "p75": 320,
            "cv": 1.636125081094582,
            "max": 328
          },
          "change": 45.45454545454545,
          "low": 41.81818181818182,
          "high": 45.45454545454545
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
            "median": 356.29999999998836,
            "p25": 354.77500000000873,
            "p75": 357.8999999999796,
            "cv": 0.5810325859289696,
            "max": 361.4000000000233
          },
          "b": {
            "median": 500.94999999998254,
            "p25": 498.0999999999767,
            "p75": 503.4750000000058,
            "cv": 0.8869241054034486,
            "max": 512.4000000000233
          },
          "change": 40.59781083356691,
          "low": 39.89615492563231,
          "high": 41.06090373282384
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 368,
            "p25": 368,
            "p75": 372,
            "cv": 1.0762232936156921,
            "max": 376
          },
          "b": {
            "median": 512,
            "p25": 512,
            "p75": 520,
            "cv": 1.2934914829676543,
            "max": 532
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
            "median": 356.9000000000233,
            "p25": 355,
            "p75": 358.82500000004075,
            "cv": 0.8243785687382801,
            "max": 364.30000000004657
          },
          "b": {
            "median": 647.5999999999767,
            "p25": 644.774999999936,
            "p75": 650.625,
            "cv": 0.6242355891748407,
            "max": 656.9000000000233
          },
          "change": 81.45138694310296,
          "low": 81.10114878115286,
          "high": 82.12384421406999
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 372,
            "p25": 367,
            "p75": 376,
            "cv": 1.4157400985183013,
            "max": 380
          },
          "b": {
            "median": 662,
            "p25": 660,
            "p75": 668,
            "cv": 1.0003938004232509,
            "max": 672
          },
          "change": 77.95698924731182,
          "low": 77.41935483870968,
          "high": 79.56989247311827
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
            "median": 55.09999999997672,
            "p25": 50.87500000005821,
            "p75": 59.27500000005239,
            "cv": 11.920461938247627,
            "max": 66.5
          },
          "b": {
            "median": 105.5,
            "p25": 100.02499999999418,
            "p75": 110.64999999999418,
            "cv": 6.359831913882802,
            "max": 117.30000000004657
          },
          "change": 91.4700544465419,
          "low": 84.5735027225278,
          "high": 100.63520871139177
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 68,
            "p25": 64,
            "p75": 76,
            "cv": 11.646234055238619,
            "max": 84
          },
          "b": {
            "median": 120,
            "p25": 116,
            "p75": 128,
            "cv": 7.2779790177648875,
            "max": 136
          },
          "change": 76.47058823529412,
          "low": 64.70588235294117,
          "high": 85.29411764705883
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
            "median": 11,
            "p25": 10,
            "p75": 13,
            "cv": 20.26908227350835,
            "max": 17
          },
          "change": 450,
          "low": 450,
          "high": 500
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
  "commit": "cf162a9",
  "machine": "linux/amd64, 4 cpus",
  "modules": 1000,
  "builds": [
    {
      "tool": "vite",
      "runs": 5,
      "medianMs": 237.865456,
      "cv": 7.999546213017688,
      "files": 3,
      "bytes": 421799
    },
    {
      "tool": "udone",
      "runs": 5,
      "medianMs": 809.049022,
      "cv": 13.576295108051614,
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
      "stalled": {},
      "metrics": [
        {
          "name": "ready",
          "unit": "ms",
          "a": {
            "median": 237.2500000000582,
            "p25": 235.30000000001746,
            "p75": 240.1249999999127,
            "cv": 1.4479537588736302,
            "max": 244.29999999993015
          },
          "b": {
            "median": 1111.100000000035,
            "p25": 1099.3250000000116,
            "p75": 1126.2000000000407,
            "cv": 1.603110423523172,
            "max": 1157
          },
          "change": 368.32455216006844,
          "low": 364.6780821916718,
          "high": 373.2560590093627
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 266,
            "p25": 264,
            "p75": 272,
            "cv": 2.051816864434259,
            "max": 280
          },
          "b": {
            "median": 1144,
            "p25": 1134,
            "p75": 1156,
            "cv": 1.5252680990635943,
            "max": 1180
          },
          "change": 330.0751879699248,
          "low": 327.0676691729323,
          "high": 334.5864661654135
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
            "median": 381.45000000001164,
            "p25": 379.7749999999651,
            "p75": 386.7250000000349,
            "cv": 1.623414891699204,
            "max": 403.39999999990687
          },
          "b": {
            "median": 1266.8000000000466,
            "p25": 1256.9000000000524,
            "p75": 1280.8499999999767,
            "cv": 1.4128842441128235,
            "max": 1312.4000000000233
          },
          "change": 232.10119281688503,
          "low": 229.42718573862803,
          "high": 235.07668108532818
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 410,
            "p25": 407,
            "p75": 416,
            "cv": 1.8626683537264004,
            "max": 432
          },
          "b": {
            "median": 1300,
            "p25": 1284,
            "p75": 1317,
            "cv": 1.6979531285501996,
            "max": 1348
          },
          "change": 217.0731707317073,
          "low": 213.65853658536585,
          "high": 220.97560975609755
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
            "median": 85.30000000004657,
            "p25": 80.52499999996508,
            "p75": 90.99999999988358,
            "cv": 9.900324259769233,
            "max": 104.10000000009313
          },
          "b": {
            "median": 856.0999999999767,
            "p25": 836.7499999999418,
            "p75": 877.9249999999302,
            "cv": 4.170500918021158,
            "max": 945.0999999998603
          },
          "change": 903.6342321213474,
          "low": 882.0618405619981,
          "high": 926.4947245010344
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 116,
            "p25": 108,
            "p75": 125,
            "cv": 9.851038424532133,
            "max": 140
          },
          "b": {
            "median": 880,
            "p25": 862,
            "p75": 902,
            "cv": 3.977928221771669,
            "max": 972
          },
          "change": 658.6206896551724,
          "low": 641.3793103448276,
          "high": 675.8620689655172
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
            "median": 340.5,
            "p25": 333,
            "p75": 357,
            "cv": 6.635752287032871,
            "max": 405
          },
          "change": 16925,
          "low": 16625,
          "high": 17625
        }
      ]
    }
  ],
  "versions": [
    "node v22.14.0",
    "vite vite/8.4.2 linux-x64 node-v22.14.0"
  ]
};

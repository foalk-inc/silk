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
  "commit": "7080281",
  "machine": "linux/amd64, 4 cpus",
  "modules": 0,
  "builds": [
    {
      "tool": "vite",
      "runs": 10,
      "medianMs": 204.36296750000002,
      "cv": 2.8099787729766055,
      "files": 3,
      "bytes": 219695
    },
    {
      "tool": "udone",
      "runs": 10,
      "medianMs": 70.00017249999999,
      "cv": 1.6014873894892907,
      "files": 7,
      "bytes": 12450
    }
  ],
  "pageLoads": [
    {
      "date": "2026-12-10",
      "browser": "Chrome/158.0.8127.107",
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
            "median": 153.59999999997672,
            "p25": 151.87500000001455,
            "p75": 166.3750000000291,
            "cv": 5.260318235283382,
            "max": 174
          },
          "b": {
            "median": 203.5,
            "p25": 196.0749999999971,
            "p75": 210.27500000000873,
            "cv": 4.342216359697941,
            "max": 226.5
          },
          "change": 32.48697916668675,
          "low": 28.44970703122466,
          "high": 35.80729166667257
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 168,
            "p25": 164,
            "p75": 176,
            "cv": 5.7142800440473565,
            "max": 192
          },
          "b": {
            "median": 216,
            "p25": 208,
            "p75": 224,
            "cv": 4.277507056302187,
            "max": 236
          },
          "change": 28.571428571428573,
          "low": 26.19047619047619,
          "high": 33.333333333333336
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
            "median": 17,
            "p25": 17,
            "p75": 17,
            "cv": 0,
            "max": 17
          },
          "change": 466.6666666666667,
          "low": 466.6666666666667,
          "high": 466.6666666666667
        },
        {
          "name": "transferred",
          "unit": "kB",
          "a": {
            "median": 69.258,
            "p25": 69.258,
            "p75": 69.258,
            "cv": 4.1560229893995274e-14,
            "max": 69.258
          },
          "b": {
            "median": 132.914,
            "p25": 132.914,
            "p75": 132.914,
            "cv": 1.0827972982523762e-13,
            "max": 132.914
          },
          "change": 91.91140373675243,
          "low": 91.91140373675243,
          "high": 91.91140373675243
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
            "median": 1,
            "p25": 1,
            "p75": 1,
            "cv": 0,
            "max": 1
          },
          "change": 0,
          "low": 0,
          "high": 0
        }
      ]
    },
    {
      "date": "2026-12-10",
      "browser": "Chrome/158.0.8127.107",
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
            "median": 253.90000000002328,
            "p25": 252.07499999998254,
            "p75": 267.3749999999709,
            "cv": 3.037256337878803,
            "max": 272.29999999993015
          },
          "b": {
            "median": 293.45000000001164,
            "p25": 291.4750000000058,
            "p75": 309.2499999999709,
            "cv": 3.0846238240483785,
            "max": 317.39999999990687
          },
          "change": 15.576998818426441,
          "low": 14.277274517548202,
          "high": 18.846002363124192
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 268,
            "p25": 264,
            "p75": 276,
            "cv": 2.9843663291541658,
            "max": 288
          },
          "b": {
            "median": 308,
            "p25": 304,
            "p75": 321,
            "cv": 3.4891202823085865,
            "max": 336
          },
          "change": 14.925373134328359,
          "low": 13.432835820895523,
          "high": 18.65671641791045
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
            "median": 17,
            "p25": 17,
            "p75": 17,
            "cv": 0,
            "max": 17
          },
          "change": 466.6666666666667,
          "low": 466.6666666666667,
          "high": 466.6666666666667
        },
        {
          "name": "transferred",
          "unit": "kB",
          "a": {
            "median": 69.258,
            "p25": 69.258,
            "p75": 69.258,
            "cv": 4.1560229893995274e-14,
            "max": 69.258
          },
          "b": {
            "median": 132.914,
            "p25": 132.914,
            "p75": 132.914,
            "cv": 1.0827972982523762e-13,
            "max": 132.914
          },
          "change": 91.91140373675243,
          "low": 91.91140373675243,
          "high": 91.91140373675243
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
            "median": 1,
            "p25": 1,
            "p75": 1,
            "cv": 0,
            "max": 1
          },
          "change": 0,
          "low": 0,
          "high": 0
        }
      ]
    },
    {
      "date": "2026-12-10",
      "browser": "Chrome/158.0.8127.107",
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
            "median": 253.09999999997672,
            "p25": 251.64999999996508,
            "p75": 254.3750000000291,
            "cv": 0.7949574000190351,
            "max": 257.4000000000233
          },
          "b": {
            "median": 447.04999999998836,
            "p25": 445.19999999995343,
            "p75": 447.8500000000349,
            "cv": 0.4620688859672116,
            "max": 450.5
          },
          "change": 76.62979059661379,
          "low": 76.13591465824945,
          "high": 77.1236665349551
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 268,
            "p25": 260,
            "p75": 268,
            "cv": 2.382541364266583,
            "max": 288
          },
          "b": {
            "median": 460,
            "p25": 456,
            "p75": 464,
            "cv": 0.9893494158132647,
            "max": 468
          },
          "change": 71.64179104477611,
          "low": 70.8955223880597,
          "high": 73.13432835820896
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
            "median": 17,
            "p25": 17,
            "p75": 17,
            "cv": 0,
            "max": 17
          },
          "change": 466.6666666666667,
          "low": 466.6666666666667,
          "high": 466.6666666666667
        },
        {
          "name": "transferred",
          "unit": "kB",
          "a": {
            "median": 69.258,
            "p25": 69.258,
            "p75": 69.258,
            "cv": 4.1560229893995274e-14,
            "max": 69.258
          },
          "b": {
            "median": 132.914,
            "p25": 132.914,
            "p75": 132.914,
            "cv": 1.0827972982523762e-13,
            "max": 132.914
          },
          "change": 91.91140373675243,
          "low": 91.91140373675243,
          "high": 91.91140373675243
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
            "median": 1,
            "p25": 1,
            "p75": 1,
            "cv": 0,
            "max": 1
          },
          "change": 0,
          "low": 0,
          "high": 0
        }
      ]
    },
    {
      "date": "2026-12-10",
      "browser": "Chrome/158.0.8127.107",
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
            "median": 34.79999999998836,
            "p25": 33.77500000002328,
            "p75": 37.59999999997672,
            "cv": 10.306299022294878,
            "max": 49.70000000006985
          },
          "b": {
            "median": 56.40000000008149,
            "p25": 53.649999999965075,
            "p75": 59.65000000008149,
            "cv": 10.076681917896106,
            "max": 72.59999999997672
          },
          "change": 62.06896551752976,
          "low": 55.17241379315536,
          "high": 68.10344827575103
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 48,
            "p25": 44,
            "p75": 52,
            "cv": 9.692104635923538,
            "max": 60
          },
          "b": {
            "median": 68,
            "p25": 64,
            "p75": 72,
            "cv": 10.648597790111964,
            "max": 92
          },
          "change": 41.666666666666664,
          "low": 41.666666666666664,
          "high": 50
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
            "median": 17,
            "p25": 17,
            "p75": 17,
            "cv": 0,
            "max": 17
          },
          "change": 466.6666666666667,
          "low": 466.6666666666667,
          "high": 466.6666666666667
        },
        {
          "name": "transferred",
          "unit": "kB",
          "a": {
            "median": 69.258,
            "p25": 69.258,
            "p75": 69.258,
            "cv": 4.1560229893995274e-14,
            "max": 69.258
          },
          "b": {
            "median": 132.914,
            "p25": 132.914,
            "p75": 132.914,
            "cv": 1.0827972982523762e-13,
            "max": 132.914
          },
          "change": 91.91140373675243,
          "low": 91.91140373675243,
          "high": 91.91140373675243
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
            "median": 8,
            "p25": 7,
            "p75": 9,
            "cv": 17.290672120940645,
            "max": 12
          },
          "change": 300,
          "low": 300,
          "high": 350
        }
      ]
    },
    {
      "date": "2026-12-10",
      "browser": "Chrome/158.0.8127.107",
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
            "median": 80.5,
            "p25": 79.27500000002328,
            "p75": 81.42500000001746,
            "cv": 2.3698519999137826,
            "max": 83.90000000002328
          },
          "b": {
            "median": 140.79999999998836,
            "p25": 139.67499999998836,
            "p75": 143.69999999998254,
            "cv": 2.5493516789625077,
            "max": 148.40000000002328
          },
          "change": 74.90683229812218,
          "low": 73.91304347818856,
          "high": 77.95031055900621
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 92,
            "p25": 88,
            "p75": 92,
            "cv": 3.3112206036410656,
            "max": 96
          },
          "b": {
            "median": 154,
            "p25": 148,
            "p75": 160,
            "cv": 3.675079681407,
            "max": 164
          },
          "change": 67.3913043478261,
          "low": 65.21739130434783,
          "high": 69.56521739130434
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
            "median": 17,
            "p25": 17,
            "p75": 17,
            "cv": 0,
            "max": 17
          },
          "change": 466.6666666666667,
          "low": 466.6666666666667,
          "high": 466.6666666666667
        },
        {
          "name": "transferred",
          "unit": "kB",
          "a": {
            "median": 0.3,
            "p25": 0.3,
            "p75": 0.3,
            "cv": 5.6218328164029713e-14,
            "max": 0.3
          },
          "b": {
            "median": 1.8,
            "p25": 1.8,
            "p75": 1.8,
            "cv": 8.745073269960192e-14,
            "max": 1.8
          },
          "change": 500,
          "low": 500,
          "high": 500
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
            "median": 1,
            "p25": 1,
            "p75": 1,
            "cv": 0,
            "max": 1
          },
          "change": 0,
          "low": 0,
          "high": 0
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
  "commit": "7080281",
  "machine": "linux/amd64, 4 cpus",
  "modules": 1000,
  "builds": [
    {
      "tool": "vite",
      "runs": 5,
      "medianMs": 267.541422,
      "cv": 1.6826426526417713,
      "files": 3,
      "bytes": 421799
    },
    {
      "tool": "udone",
      "runs": 5,
      "medianMs": 1452.026931,
      "cv": 1.3487070773829695,
      "files": 7,
      "bytes": 268119
    }
  ],
  "pageLoads": [
    {
      "date": "2026-12-10",
      "browser": "Chrome/158.0.8127.107",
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
            "median": 191.6500000000815,
            "p25": 185.27499999993597,
            "p75": 203.9999999999709,
            "cv": 4.8809532964820015,
            "max": 210.19999999995343
          },
          "b": {
            "median": 235.15000000002328,
            "p25": 231.04999999998836,
            "p75": 251.85000000003492,
            "cv": 5.017881957024467,
            "max": 264
          },
          "change": 22.697625880471325,
          "low": 16.54056874510731,
          "high": 31.67231933207807
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 224,
            "p25": 216,
            "p75": 232,
            "cv": 4.013939192492974,
            "max": 240
          },
          "b": {
            "median": 268,
            "p25": 260,
            "p75": 288,
            "cv": 5.877668510386612,
            "max": 300
          },
          "change": 19.642857142857142,
          "low": 14.285714285714286,
          "high": 29.464285714285715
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
            "median": 17,
            "p25": 17,
            "p75": 17,
            "cv": 0,
            "max": 17
          },
          "change": 466.6666666666667,
          "low": 466.6666666666667,
          "high": 466.6666666666667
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
            "median": 162.328,
            "p25": 162.328,
            "p75": 162.328,
            "cv": 0,
            "max": 162.328
          },
          "change": 100.9009900990099,
          "low": 100.9009900990099,
          "high": 100.9009900990099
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
            "median": 1,
            "p25": 1,
            "p75": 1,
            "cv": 0,
            "max": 1
          },
          "change": 0,
          "low": 0,
          "high": 0
        }
      ]
    },
    {
      "date": "2026-12-10",
      "browser": "Chrome/158.0.8127.107",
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
            "median": 283.1500000000233,
            "p25": 282.2249999999185,
            "p75": 284.82500000004075,
            "cv": 1.6907008370836867,
            "max": 296.29999999993015
          },
          "b": {
            "median": 325.9999999999418,
            "p25": 322.57500000006985,
            "p75": 341.9999999999709,
            "cv": 2.901977906829169,
            "max": 345.29999999993015
          },
          "change": 15.133321560980042,
          "low": 13.808935193371095,
          "high": 18.41779975278792
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 308,
            "p25": 308,
            "p75": 312,
            "cv": 1.5377338062140231,
            "max": 320
          },
          "b": {
            "median": 350,
            "p25": 347,
            "p75": 364,
            "cv": 3.6378871169162643,
            "max": 384
          },
          "change": 13.636363636363637,
          "low": 12.337662337662337,
          "high": 17.532467532467532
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
            "median": 17,
            "p25": 17,
            "p75": 17,
            "cv": 0,
            "max": 17
          },
          "change": 466.6666666666667,
          "low": 466.6666666666667,
          "high": 466.6666666666667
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
            "median": 162.328,
            "p25": 162.328,
            "p75": 162.328,
            "cv": 0,
            "max": 162.328
          },
          "change": 100.9009900990099,
          "low": 100.9009900990099,
          "high": 100.9009900990099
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
            "median": 1,
            "p25": 1,
            "p75": 1,
            "cv": 0,
            "max": 1
          },
          "change": 0,
          "low": 0,
          "high": 0
        }
      ]
    },
    {
      "date": "2026-12-10",
      "browser": "Chrome/158.0.8127.107",
      "protocol": "http/1.1",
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
            "median": 283.75,
            "p25": 282.1499999999651,
            "p75": 288.57500000001164,
            "cv": 1.337892110279485,
            "max": 291.19999999995343
          },
          "b": {
            "median": 482.20000000001164,
            "p25": 480.67499999995925,
            "p75": 483.2750000000524,
            "cv": 0.4321757498332248,
            "max": 486.29999999993015
          },
          "change": 69.93832599119354,
          "low": 68.37004405286343,
          "high": 70.62555066080115
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 308,
            "p25": 308,
            "p75": 316,
            "cv": 1.6856105310373872,
            "max": 320
          },
          "b": {
            "median": 508,
            "p25": 504,
            "p75": 512,
            "cv": 0.9853392458903418,
            "max": 520
          },
          "change": 64.93506493506493,
          "low": 62.33766233766234,
          "high": 65.58441558441558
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
            "median": 17,
            "p25": 17,
            "p75": 17,
            "cv": 0,
            "max": 17
          },
          "change": 466.6666666666667,
          "low": 466.6666666666667,
          "high": 466.6666666666667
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
            "median": 162.328,
            "p25": 162.328,
            "p75": 162.328,
            "cv": 0,
            "max": 162.328
          },
          "change": 100.9009900990099,
          "low": 100.9009900990099,
          "high": 100.9009900990099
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
            "median": 1,
            "p25": 1,
            "p75": 1,
            "cv": 0,
            "max": 1
          },
          "change": 0,
          "low": 0,
          "high": 0
        }
      ]
    },
    {
      "date": "2026-12-10",
      "browser": "Chrome/158.0.8127.107",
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
            "median": 73.89999999996508,
            "p25": 72.17499999995925,
            "p75": 76.625,
            "cv": 4.583605621073758,
            "max": 82
          },
          "b": {
            "median": 92.25,
            "p25": 90.92499999998836,
            "p75": 96.22500000000582,
            "cv": 5.6155356414590045,
            "max": 104.80000000004657
          },
          "change": 24.830852503441943,
          "low": 21.04194857915522,
          "high": 28.892083897216878
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 104,
            "p25": 100,
            "p75": 105,
            "cv": 4.742045408937135,
            "max": 112
          },
          "b": {
            "median": 128,
            "p25": 123,
            "p75": 132,
            "cv": 4.914435115384154,
            "max": 140
          },
          "change": 23.076923076923077,
          "low": 19.23076923076923,
          "high": 30.76923076923077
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
            "median": 17,
            "p25": 17,
            "p75": 17,
            "cv": 0,
            "max": 17
          },
          "change": 466.6666666666667,
          "low": 466.6666666666667,
          "high": 466.6666666666667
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
            "median": 162.328,
            "p25": 162.328,
            "p75": 162.328,
            "cv": 0,
            "max": 162.328
          },
          "change": 100.9009900990099,
          "low": 100.9009900990099,
          "high": 100.9009900990099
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
            "median": 9,
            "p25": 8,
            "p75": 9,
            "cv": 11.422970337203289,
            "max": 11
          },
          "change": 350,
          "low": 300,
          "high": 350
        }
      ]
    },
    {
      "date": "2026-12-10",
      "browser": "Chrome/158.0.8127.107",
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
            "median": 113.60000000003492,
            "p25": 110.92500000001746,
            "p75": 115.82499999995343,
            "cv": 2.707960503014607,
            "max": 118.09999999997672
          },
          "b": {
            "median": 166.0000000000582,
            "p25": 162.89999999999418,
            "p75": 170.17499999995925,
            "cv": 3.332970471064667,
            "max": 182
          },
          "change": 46.1267605633866,
          "low": 43.48591549296487,
          "high": 48.85673415491302
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 140,
            "p25": 139,
            "p75": 144,
            "cv": 4.215946451244842,
            "max": 156
          },
          "b": {
            "median": 192,
            "p25": 188,
            "p75": 201,
            "cv": 4.668205674614092,
            "max": 216
          },
          "change": 37.142857142857146,
          "low": 31.428571428571427,
          "high": 42.857142857142854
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
            "median": 17,
            "p25": 17,
            "p75": 17,
            "cv": 0,
            "max": 17
          },
          "change": 466.6666666666667,
          "low": 466.6666666666667,
          "high": 466.6666666666667
        },
        {
          "name": "transferred",
          "unit": "kB",
          "a": {
            "median": 0.3,
            "p25": 0.3,
            "p75": 0.3,
            "cv": 1.898441315419856e-14,
            "max": 0.3
          },
          "b": {
            "median": 1.8,
            "p25": 1.8,
            "p75": 1.8,
            "cv": 0,
            "max": 1.8
          },
          "change": 500,
          "low": 500,
          "high": 500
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
            "median": 1,
            "p25": 1,
            "p75": 1,
            "cv": 0,
            "max": 1
          },
          "change": 0,
          "low": 0,
          "high": 0
        }
      ]
    }
  ],
  "versions": [
    "node v22.14.0",
    "vite vite/8.4.2 linux-x64 node-v22.14.0"
  ]
};

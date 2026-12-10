// Generated from the -json output of bench/pageload; see the Benchmarks page.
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
  readonly plain: Stats;
  readonly preload: Stats;
  readonly change: number;
  readonly low: number;
  readonly high: number;
}

export interface Report {
  readonly date: string;
  readonly commit: string;
  readonly browser: string;
  readonly protocol: string;
  readonly rttMs: number;
  readonly mbps: number;
  readonly runs: number;
  readonly stalled: Readonly<Record<string, number>>;
  readonly metrics: readonly Metric[];
}

export const results: readonly Report[] = [
  {
    "date": "2026-12-10",
    "commit": "9ac8f24",
    "browser": "Chrome/158.0.8127.108",
    "protocol": "h2",
    "rttMs": 20,
    "mbps": 20,
    "runs": 40,
    "stalled": {},
    "metrics": [
      {
        "name": "ready",
        "unit": "ms",
        "plain": {
          "median": 651.0500001907349,
          "p25": 638.2000000476837,
          "p75": 659.3999998569489,
          "cv": 4.337389495581543,
          "max": 685.7999997138977
        },
        "preload": {
          "median": 500.10000014305115,
          "p25": 488.89999997615814,
          "p75": 507.72499990463257,
          "cv": 3.679882117482735,
          "max": 550.5
        },
        "change": -23.18562322455428,
        "low": -24.31476075643153,
        "high": -21.7187620072163
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 788,
          "p25": 772,
          "p75": 811,
          "cv": 5.534772612271447,
          "max": 952
        },
        "preload": {
          "median": 652,
          "p25": 631,
          "p75": 690,
          "cv": 7.026715510130615,
          "max": 752
        },
        "change": -17.258883248730964,
        "low": -19.543147208121827,
        "high": -14.467005076142131
      },
      {
        "name": "requests",
        "unit": "",
        "plain": {
          "median": 65,
          "p25": 65,
          "p75": 65,
          "cv": 0,
          "max": 65
        },
        "preload": {
          "median": 65,
          "p25": 65,
          "p75": 65,
          "cv": 0,
          "max": 65
        },
        "change": 0,
        "low": 0,
        "high": 0
      },
      {
        "name": "transferred",
        "unit": "kB",
        "plain": {
          "median": 844.582,
          "p25": 844.582,
          "p75": 844.582,
          "cv": 6.81610169764055e-14,
          "max": 844.582
        },
        "preload": {
          "median": 854.499,
          "p25": 854.499,
          "p75": 854.499,
          "cv": 0,
          "max": 854.499
        },
        "change": 1.1741903095258992,
        "low": 1.1741903095258992,
        "high": 1.1741903095258992
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 12,
          "p25": 12,
          "p75": 13,
          "cv": 5.46827858822109,
          "max": 14
        },
        "preload": {
          "median": 1,
          "p25": 1,
          "p75": 1,
          "cv": 0,
          "max": 1
        },
        "change": -91.66666666666667,
        "low": -91.66666666666667,
        "high": -91.66666666666667
      }
    ]
  },
  {
    "date": "2026-12-10",
    "commit": "9ac8f24",
    "browser": "Chrome/158.0.8127.108",
    "protocol": "h2",
    "rttMs": 50,
    "mbps": 20,
    "runs": 40,
    "stalled": {
      "preload": 3
    },
    "metrics": [
      {
        "name": "ready",
        "unit": "ms",
        "plain": {
          "median": 885.9500002861023,
          "p25": 873.5,
          "p75": 893.2499997615814,
          "cv": 1.8132129454031463,
          "max": 921.6999998092651
        },
        "preload": {
          "median": 603.5,
          "p25": 591.4000000953674,
          "p75": 610.5999999046326,
          "cv": 2.059127436940779,
          "max": 630.6999998092651
        },
        "change": -31.881031682926793,
        "low": -32.83481006411284,
        "high": -30.870816573716432
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 996,
          "p25": 980,
          "p75": 1012,
          "cv": 3.2392170930979174,
          "max": 1136
        },
        "preload": {
          "median": 720,
          "p25": 696,
          "p75": 736,
          "cv": 4.869360533764692,
          "max": 816
        },
        "change": -27.710843373493976,
        "low": -28.91566265060241,
        "high": -26.70682730923695
      },
      {
        "name": "requests",
        "unit": "",
        "plain": {
          "median": 65,
          "p25": 65,
          "p75": 65,
          "cv": 0,
          "max": 65
        },
        "preload": {
          "median": 65,
          "p25": 65,
          "p75": 65,
          "cv": 0,
          "max": 65
        },
        "change": 0,
        "low": 0,
        "high": 0
      },
      {
        "name": "transferred",
        "unit": "kB",
        "plain": {
          "median": 844.582,
          "p25": 844.582,
          "p75": 844.582,
          "cv": 6.81610169764055e-14,
          "max": 844.582
        },
        "preload": {
          "median": 854.499,
          "p25": 854.499,
          "p75": 854.499,
          "cv": 1.3488021181244609e-14,
          "max": 854.499
        },
        "change": 1.1741903095258992,
        "low": 1.1741903095258992,
        "high": 1.1741903095258992
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 10,
          "p25": 10,
          "p75": 11,
          "cv": 7.480905808226112,
          "max": 11
        },
        "preload": {
          "median": 1,
          "p25": 1,
          "p75": 1,
          "cv": 0,
          "max": 1
        },
        "change": -90,
        "low": -90,
        "high": -90
      }
    ]
  },
  {
    "date": "2026-12-10",
    "commit": "9ac8f24",
    "browser": "Chrome/158.0.8127.108",
    "protocol": "h2",
    "rttMs": 100,
    "mbps": 20,
    "runs": 40,
    "stalled": {},
    "metrics": [
      {
        "name": "ready",
        "unit": "ms",
        "plain": {
          "median": 1271.2000000476837,
          "p25": 1261.8500001430511,
          "p75": 1279.6000000238419,
          "cv": 3.5273799085681605,
          "max": 1332.1999998092651
        },
        "preload": {
          "median": 753.5499999523163,
          "p25": 740.5749999284744,
          "p75": 761.9750001430511,
          "cv": 2.332129341297885,
          "max": 793.3000001907349
        },
        "change": -40.72136564474119,
        "low": -41.63388921819767,
        "high": -39.93854232456196
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 1418,
          "p25": 1391,
          "p75": 1437,
          "cv": 3.667804010918743,
          "max": 1500
        },
        "preload": {
          "median": 898,
          "p25": 879,
          "p75": 920,
          "cv": 4.919335278167115,
          "max": 1084
        },
        "change": -36.67136812411848,
        "low": -38.081805359661494,
        "high": -34.41466854724965
      },
      {
        "name": "requests",
        "unit": "",
        "plain": {
          "median": 65,
          "p25": 65,
          "p75": 65,
          "cv": 0,
          "max": 65
        },
        "preload": {
          "median": 65,
          "p25": 65,
          "p75": 65,
          "cv": 0,
          "max": 65
        },
        "change": 0,
        "low": 0,
        "high": 0
      },
      {
        "name": "transferred",
        "unit": "kB",
        "plain": {
          "median": 844.582,
          "p25": 844.582,
          "p75": 844.582,
          "cv": 6.81610169764055e-14,
          "max": 844.582
        },
        "preload": {
          "median": 854.499,
          "p25": 854.499,
          "p75": 854.499,
          "cv": 0,
          "max": 854.499
        },
        "change": 1.1741903095258992,
        "low": 1.1741903095258992,
        "high": 1.1741903095258992
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 6,
          "p25": 6,
          "p75": 7,
          "cv": 9.186168402659627,
          "max": 8
        },
        "preload": {
          "median": 1,
          "p25": 1,
          "p75": 1,
          "cv": 0,
          "max": 1
        },
        "change": -83.33333333333333,
        "low": -83.33333333333333,
        "high": -83.33333333333333
      }
    ]
  },
  {
    "date": "2026-12-10",
    "commit": "9ac8f24",
    "browser": "Chrome/158.0.8127.108",
    "protocol": "http/1.1",
    "rttMs": 100,
    "mbps": 20,
    "runs": 40,
    "stalled": {},
    "metrics": [
      {
        "name": "ready",
        "unit": "ms",
        "plain": {
          "median": 1912.3999998569489,
          "p25": 1891.1750001907349,
          "p75": 1934.424999833107,
          "cv": 6.509311857290759,
          "max": 2594.4000000953674
        },
        "preload": {
          "median": 1703.5,
          "p25": 1688.25,
          "p75": 1718.5249997377396,
          "cv": 2.511430073082912,
          "max": 1914.6999998092651
        },
        "change": -10.92344697095665,
        "low": -11.958795246978116,
        "high": -9.906400337892435
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 2102,
          "p25": 2055,
          "p75": 2133,
          "cv": 8.463727726063453,
          "max": 2824
        },
        "preload": {
          "median": 1884,
          "p25": 1852,
          "p75": 1926,
          "cv": 3.132833700713757,
          "max": 2084
        },
        "change": -10.371075166508087,
        "low": -11.037107516650808,
        "high": -8.753568030447193
      },
      {
        "name": "requests",
        "unit": "",
        "plain": {
          "median": 65,
          "p25": 65,
          "p75": 65,
          "cv": 0,
          "max": 65
        },
        "preload": {
          "median": 65,
          "p25": 65,
          "p75": 65,
          "cv": 0,
          "max": 65
        },
        "change": 0,
        "low": 0,
        "high": 0
      },
      {
        "name": "transferred",
        "unit": "kB",
        "plain": {
          "median": 844.582,
          "p25": 844.582,
          "p75": 844.582,
          "cv": 6.81610169764055e-14,
          "max": 844.582
        },
        "preload": {
          "median": 854.499,
          "p25": 854.499,
          "p75": 854.499,
          "cv": 0,
          "max": 854.499
        },
        "change": 1.1741903095258992,
        "low": 1.1741903095258992,
        "high": 1.1741903095258992
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 9,
          "p25": 9,
          "p75": 9,
          "cv": 5.456573463249299,
          "max": 11
        },
        "preload": {
          "median": 1,
          "p25": 1,
          "p75": 1,
          "cv": 0,
          "max": 1
        },
        "change": -88.88888888888889,
        "low": -88.88888888888889,
        "high": -88.88888888888889
      }
    ]
  },
  {
    "date": "2026-12-10",
    "commit": "9ac8f24",
    "browser": "Chrome/158.0.8127.108",
    "protocol": "h2",
    "rttMs": 0,
    "mbps": 0,
    "runs": 40,
    "stalled": {},
    "metrics": [
      {
        "name": "ready",
        "unit": "ms",
        "plain": {
          "median": 203.64999985694885,
          "p25": 189.70000004768372,
          "p75": 221.17499995231628,
          "cv": 21.958174296327254,
          "max": 449.5
        },
        "preload": {
          "median": 200.19999980926514,
          "p25": 190.69999992847443,
          "p75": 212.2499998807907,
          "cv": 19.53585618163811,
          "max": 341
        },
        "change": -1.6940830101188908,
        "low": -5.573287460154785,
        "high": 4.247483243116301
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 388,
          "p25": 347,
          "p75": 416,
          "cv": 26.80386955487177,
          "max": 920
        },
        "preload": {
          "median": 382,
          "p25": 364,
          "p75": 409,
          "cv": 14.965218037666231,
          "max": 564
        },
        "change": -1.5463917525773196,
        "low": -6.713917525773192,
        "high": 6.701030927835052
      },
      {
        "name": "requests",
        "unit": "",
        "plain": {
          "median": 65,
          "p25": 65,
          "p75": 65,
          "cv": 0,
          "max": 65
        },
        "preload": {
          "median": 65,
          "p25": 65,
          "p75": 65,
          "cv": 0,
          "max": 65
        },
        "change": 0,
        "low": 0,
        "high": 0
      },
      {
        "name": "transferred",
        "unit": "kB",
        "plain": {
          "median": 844.582,
          "p25": 844.582,
          "p75": 844.582,
          "cv": 6.81610169764055e-14,
          "max": 844.582
        },
        "preload": {
          "median": 854.499,
          "p25": 854.499,
          "p75": 854.499,
          "cv": 0,
          "max": 854.499
        },
        "change": 1.1741903095258992,
        "low": 1.1741903095258992,
        "high": 1.1741903095258992
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 53,
          "p25": 51,
          "p75": 55.25,
          "cv": 4.562819043542892,
          "max": 60
        },
        "preload": {
          "median": 50,
          "p25": 47.75,
          "p75": 52,
          "cv": 6.944353881237363,
          "max": 59
        },
        "change": -5.660377358490566,
        "low": -9.433962264150944,
        "high": -2.830188679245283
      }
    ]
  }
];

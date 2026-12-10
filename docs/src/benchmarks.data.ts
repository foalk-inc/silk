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
  readonly repeat?: boolean; // a returning visit, with the cache of a first one
  readonly runs: number;
  readonly stalled: Readonly<Record<string, number>>;
  readonly metrics: readonly Metric[];
}

export const results: readonly Report[] = [
  {
    "date": "2026-12-10",
    "commit": "7080281",
    "browser": "Chrome/158.0.8127.107",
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
          "median": 350.8499999999767,
          "p25": 341.92500000004657,
          "p75": 371.5250000000233,
          "cv": 5.149867828071649,
          "max": 394.9000000001397
        },
        "preload": {
          "median": 285.5,
          "p25": 273,
          "p75": 290.2499999998836,
          "cv": 5.4504923151149205,
          "max": 315.39999999990687
        },
        "change": -18.626193529993174,
        "low": -22.944278181561423,
        "high": -17.072823143834594
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 336,
          "p25": 328,
          "p75": 356,
          "cv": 5.42198717198315,
          "max": 380
        },
        "preload": {
          "median": 268,
          "p25": 263,
          "p75": 277,
          "cv": 5.830019421585409,
          "max": 300
        },
        "change": -20.238095238095237,
        "low": -23.824404761904756,
        "high": -17.261904761904763
      },
      {
        "name": "requests",
        "unit": "",
        "plain": {
          "median": 54,
          "p25": 54,
          "p75": 54,
          "cv": 0,
          "max": 54
        },
        "preload": {
          "median": 54,
          "p25": 54,
          "p75": 54,
          "cv": 0,
          "max": 54
        },
        "change": 0,
        "low": 0,
        "high": 0
      },
      {
        "name": "transferred",
        "unit": "kB",
        "plain": {
          "median": 284.138,
          "p25": 284.138,
          "p75": 284.138,
          "cv": 8.104170232769489e-14,
          "max": 284.138
        },
        "preload": {
          "median": 284.679,
          "p25": 284.679,
          "p75": 284.679,
          "cv": 2.0221922951804122e-14,
          "max": 284.679
        },
        "change": 0.19040043922319325,
        "low": 0.19040043922319325,
        "high": 0.19040043922319325
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 10,
          "p25": 10,
          "p75": 11,
          "cv": 7.701978894231536,
          "max": 12
        },
        "preload": {
          "median": 3,
          "p25": 3,
          "p75": 3,
          "cv": 0,
          "max": 3
        },
        "change": -70,
        "low": -70,
        "high": -70
      }
    ]
  },
  {
    "date": "2026-12-10",
    "commit": "7080281",
    "browser": "Chrome/158.0.8127.107",
    "protocol": "h2",
    "rttMs": 50,
    "mbps": 20,
    "runs": 40,
    "stalled": {},
    "metrics": [
      {
        "name": "ready",
        "unit": "ms",
        "plain": {
          "median": 542,
          "p25": 535.3499999999767,
          "p75": 565.4500000001863,
          "cv": 3.4328192768815198,
          "max": 595.1999999999534
        },
        "preload": {
          "median": 355.2499999998836,
          "p25": 350.8000000001048,
          "p75": 364.0749999998952,
          "cv": 2.752577682265527,
          "max": 379.0999999998603
        },
        "change": -34.45571955721705,
        "low": -37.56480627305865,
        "high": -33.27490774909414
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 496,
          "p25": 492,
          "p75": 520,
          "cv": 3.631974564662285,
          "max": 548
        },
        "preload": {
          "median": 312,
          "p25": 308,
          "p75": 320,
          "cv": 3.1708315156135125,
          "max": 336
        },
        "change": -37.096774193548384,
        "low": -40.725806451612904,
        "high": -35.88709677419355
      },
      {
        "name": "requests",
        "unit": "",
        "plain": {
          "median": 54,
          "p25": 54,
          "p75": 54,
          "cv": 0,
          "max": 54
        },
        "preload": {
          "median": 54,
          "p25": 54,
          "p75": 54,
          "cv": 0,
          "max": 54
        },
        "change": 0,
        "low": 0,
        "high": 0
      },
      {
        "name": "transferred",
        "unit": "kB",
        "plain": {
          "median": 284.138,
          "p25": 284.138,
          "p75": 284.138,
          "cv": 8.104170232769489e-14,
          "max": 284.138
        },
        "preload": {
          "median": 284.679,
          "p25": 284.679,
          "p75": 284.679,
          "cv": 2.0221922951804122e-14,
          "max": 284.679
        },
        "change": 0.19040043922319325,
        "low": 0.19040043922319325,
        "high": 0.19040043922319325
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 7,
          "p25": 7,
          "p75": 8,
          "cv": 7.258415859507985,
          "max": 9
        },
        "preload": {
          "median": 3,
          "p25": 3,
          "p75": 3,
          "cv": 0,
          "max": 3
        },
        "change": -57.142857142857146,
        "low": -57.142857142857146,
        "high": -57.142857142857146
      }
    ]
  },
  {
    "date": "2026-12-10",
    "commit": "7080281",
    "browser": "Chrome/158.0.8127.107",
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
          "median": 929.3499999999767,
          "p25": 923.6000000000931,
          "p75": 933.0500000000466,
          "cv": 0.714900898968039,
          "max": 944.7999999998137
        },
        "preload": {
          "median": 500.80000000004657,
          "p25": 498.42500000004657,
          "p75": 504.6250000001164,
          "cv": 1.3633646726041362,
          "max": 520.6000000000931
        },
        "change": -46.11287458976068,
        "low": -46.45182116532676,
        "high": -45.74164738797018
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 832,
          "p25": 828,
          "p75": 840,
          "cv": 0.8200003973766046,
          "max": 848
        },
        "preload": {
          "median": 404,
          "p25": 403,
          "p75": 408,
          "cv": 1.7570159135389867,
          "max": 424
        },
        "change": -51.44230769230769,
        "low": -51.92307692307692,
        "high": -50.96153846153846
      },
      {
        "name": "requests",
        "unit": "",
        "plain": {
          "median": 54,
          "p25": 54,
          "p75": 54,
          "cv": 0,
          "max": 54
        },
        "preload": {
          "median": 54,
          "p25": 54,
          "p75": 54,
          "cv": 0,
          "max": 54
        },
        "change": 0,
        "low": 0,
        "high": 0
      },
      {
        "name": "transferred",
        "unit": "kB",
        "plain": {
          "median": 284.138,
          "p25": 284.138,
          "p75": 284.138,
          "cv": 8.104170232769489e-14,
          "max": 284.138
        },
        "preload": {
          "median": 284.679,
          "p25": 284.679,
          "p75": 284.679,
          "cv": 2.0221922951804122e-14,
          "max": 284.679
        },
        "change": 0.19040043922319325,
        "low": 0.19040043922319325,
        "high": 0.19040043922319325
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 7,
          "p25": 7,
          "p75": 7,
          "cv": 2.250731430724825,
          "max": 8
        },
        "preload": {
          "median": 3,
          "p25": 3,
          "p75": 3,
          "cv": 0,
          "max": 3
        },
        "change": -57.142857142857146,
        "low": -57.142857142857146,
        "high": -57.142857142857146
      }
    ]
  },
  {
    "date": "2026-12-10",
    "commit": "7080281",
    "browser": "Chrome/158.0.8127.107",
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
          "median": 1433.4000000000233,
          "p25": 1432.0999999998603,
          "p75": 1435.600000000035,
          "cv": 0.19339472140570635,
          "max": 1439.8999999999069
        },
        "preload": {
          "median": 1193.1499999999069,
          "p25": 1190.0500000000466,
          "p75": 1194.5499999999884,
          "cv": 0.2661247473348847,
          "max": 1199
        },
        "change": -16.76084833264354,
        "low": -16.95269987443229,
        "high": -16.67713129622176
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 1336,
          "p25": 1336,
          "p75": 1340,
          "cv": 0.2603680049728806,
          "max": 1348
        },
        "preload": {
          "median": 1096,
          "p25": 1092,
          "p75": 1100,
          "cv": 0.34856490626626263,
          "max": 1104
        },
        "change": -17.964071856287426,
        "low": -18.263473053892216,
        "high": -17.81437125748503
      },
      {
        "name": "requests",
        "unit": "",
        "plain": {
          "median": 54,
          "p25": 54,
          "p75": 54,
          "cv": 0,
          "max": 54
        },
        "preload": {
          "median": 54,
          "p25": 54,
          "p75": 54,
          "cv": 0,
          "max": 54
        },
        "change": 0,
        "low": 0,
        "high": 0
      },
      {
        "name": "transferred",
        "unit": "kB",
        "plain": {
          "median": 284.138,
          "p25": 284.138,
          "p75": 284.138,
          "cv": 8.104170232769489e-14,
          "max": 284.138
        },
        "preload": {
          "median": 284.679,
          "p25": 284.679,
          "p75": 284.679,
          "cv": 2.0221922951804122e-14,
          "max": 284.679
        },
        "change": 0.19040043922319325,
        "low": 0.19040043922319325,
        "high": 0.19040043922319325
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 11,
          "p25": 11,
          "p75": 11,
          "cv": 0,
          "max": 11
        },
        "preload": {
          "median": 3,
          "p25": 3,
          "p75": 3,
          "cv": 0,
          "max": 3
        },
        "change": -72.72727272727273,
        "low": -72.72727272727273,
        "high": -72.72727272727273
      }
    ]
  },
  {
    "date": "2026-12-10",
    "commit": "7080281",
    "browser": "Chrome/158.0.8127.107",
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
          "median": 143.30000000004657,
          "p25": 137.875,
          "p75": 148.05000000010477,
          "cv": 7.385305345902618,
          "max": 184.9000000001397
        },
        "preload": {
          "median": 128.69999999995343,
          "p25": 125.40000000008149,
          "p75": 135.02500000002328,
          "cv": 6.570145099962425,
          "max": 148
        },
        "change": -10.188415910738582,
        "low": -12.281926029288902,
        "high": -7.186845778119303
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 152,
          "p25": 144,
          "p75": 156,
          "cv": 6.266741652535239,
          "max": 184
        },
        "preload": {
          "median": 136,
          "p25": 132,
          "p75": 140,
          "cv": 4.710208607823657,
          "max": 152
        },
        "change": -10.526315789473685,
        "low": -13.157894736842104,
        "high": -5.2631578947368425
      },
      {
        "name": "requests",
        "unit": "",
        "plain": {
          "median": 54,
          "p25": 54,
          "p75": 54,
          "cv": 0,
          "max": 54
        },
        "preload": {
          "median": 54,
          "p25": 54,
          "p75": 54,
          "cv": 0,
          "max": 54
        },
        "change": 0,
        "low": 0,
        "high": 0
      },
      {
        "name": "transferred",
        "unit": "kB",
        "plain": {
          "median": 284.138,
          "p25": 284.138,
          "p75": 284.138,
          "cv": 8.104170232769489e-14,
          "max": 284.138
        },
        "preload": {
          "median": 284.679,
          "p25": 284.679,
          "p75": 284.679,
          "cv": 2.0221922951804122e-14,
          "max": 284.679
        },
        "change": 0.19040043922319325,
        "low": 0.19040043922319325,
        "high": 0.19040043922319325
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 34,
          "p25": 32.75,
          "p75": 36,
          "cv": 9.17980128058294,
          "max": 42
        },
        "preload": {
          "median": 26,
          "p25": 24,
          "p75": 29,
          "cv": 12.829638856707254,
          "max": 36
        },
        "change": -23.529411764705884,
        "low": -29.41176470588235,
        "high": -14.705882352941176
      }
    ]
  },
  {
    "date": "2026-12-10",
    "commit": "7080281",
    "browser": "Chrome/158.0.8127.107",
    "protocol": "h2",
    "rttMs": 50,
    "mbps": 20,
    "repeat": true,
    "runs": 40,
    "stalled": {},
    "metrics": [
      {
        "name": "ready",
        "unit": "ms",
        "plain": {
          "median": 214.90000000002328,
          "p25": 213.67499999987194,
          "p75": 218.32499999995343,
          "cv": 2.079001969999478,
          "max": 226.69999999995343
        },
        "preload": {
          "median": 217.29999999993015,
          "p25": 213.04999999993015,
          "p75": 222.59999999997672,
          "cv": 3.1492665902966417,
          "max": 238.5999999998603
        },
        "change": 1.1167985108918603,
        "low": -0.3495812005561943,
        "high": 2.349930200170007
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 178,
          "p25": 172,
          "p75": 184,
          "cv": 4.131517566941013,
          "max": 196
        },
        "preload": {
          "median": 180,
          "p25": 172,
          "p75": 180,
          "cv": 3.736532875763507,
          "max": 196
        },
        "change": 1.1235955056179776,
        "low": -2.247191011235955,
        "high": 2.247191011235955
      },
      {
        "name": "requests",
        "unit": "",
        "plain": {
          "median": 54,
          "p25": 54,
          "p75": 54,
          "cv": 0,
          "max": 54
        },
        "preload": {
          "median": 54,
          "p25": 54,
          "p75": 54,
          "cv": 0,
          "max": 54
        },
        "change": 0,
        "low": 0,
        "high": 0
      },
      {
        "name": "transferred",
        "unit": "kB",
        "plain": {
          "median": 1.219,
          "p25": 1.219,
          "p75": 1.219,
          "cv": 5.534207858641153e-14,
          "max": 1.219
        },
        "preload": {
          "median": 1.219,
          "p25": 1.219,
          "p75": 1.219,
          "cv": 5.534207858641153e-14,
          "max": 1.219
        },
        "change": 0,
        "low": 0,
        "high": 0
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 2,
          "p25": 2,
          "p75": 2,
          "cv": 0,
          "max": 2
        },
        "preload": {
          "median": 3,
          "p25": 3,
          "p75": 3,
          "cv": 0,
          "max": 3
        },
        "change": 50,
        "low": 50,
        "high": 50
      }
    ]
  }
];

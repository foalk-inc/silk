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
    "commit": "7fd478b",
    "browser": "Chrome/158.0.8127.88",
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
          "median": 373.30000000004657,
          "p25": 370.8999999999651,
          "p75": 375.4250000001048,
          "cv": 2.000685592088774,
          "max": 410.89999999990687
        },
        "preload": {
          "median": 305.55000000004657,
          "p25": 301.04999999993015,
          "p75": 308.5250000000233,
          "cv": 2.0362200515712723,
          "max": 320.69999999995343
        },
        "change": -18.14894186980754,
        "low": -19.01955531746787,
        "high": -17.505692472535017
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 360,
          "p25": 356,
          "p75": 364,
          "cv": 2.183404482632348,
          "max": 400
        },
        "preload": {
          "median": 292,
          "p25": 291,
          "p75": 296,
          "cv": 2.198965879046623,
          "max": 312
        },
        "change": -18.88888888888889,
        "low": -18.88888888888889,
        "high": -17.77777777777778
      },
      {
        "name": "requests",
        "unit": "",
        "plain": {
          "median": 72,
          "p25": 72,
          "p75": 72,
          "cv": 0,
          "max": 72
        },
        "preload": {
          "median": 72,
          "p25": 72,
          "p75": 72,
          "cv": 0,
          "max": 72
        },
        "change": 0,
        "low": 0,
        "high": 0
      },
      {
        "name": "transferred",
        "unit": "kB",
        "plain": {
          "median": 292.508,
          "p25": 292.508,
          "p75": 292.508,
          "cv": 3.9361363135344326e-14,
          "max": 292.508
        },
        "preload": {
          "median": 293.211,
          "p25": 293.211,
          "p75": 293.211,
          "cv": 3.9266990692686485e-14,
          "max": 293.211
        },
        "change": 0.24033530706853537,
        "low": 0.24033530706853537,
        "high": 0.24033530706853537
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 10,
          "p25": 10,
          "p75": 11,
          "cv": 6.820141657518408,
          "max": 13
        },
        "preload": {
          "median": 3,
          "p25": 3,
          "p75": 3,
          "cv": 0,
          "max": 3
        },
        "change": -70,
        "low": -80,
        "high": -70
      }
    ]
  },
  {
    "date": "2026-12-10",
    "commit": "7fd478b",
    "browser": "Chrome/158.0.8127.88",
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
          "median": 618.0999999999767,
          "p25": 616.3249999999534,
          "p75": 620.2749999999651,
          "cv": 0.570927104946949,
          "max": 630.4000000001397
        },
        "preload": {
          "median": 404.64999999990687,
          "p25": 402.05000000004657,
          "p75": 405.7750000000233,
          "cv": 4.4331223321704725,
          "max": 516
        },
        "change": -34.533247047415934,
        "low": -34.84893221163893,
        "high": -34.32292509301277
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 576,
          "p25": 572,
          "p75": 577,
          "cv": 0.7116874274299986,
          "max": 588
        },
        "preload": {
          "median": 360,
          "p25": 360,
          "p75": 364,
          "cv": 4.933970825241572,
          "max": 472
        },
        "change": -37.5,
        "low": -37.5,
        "high": -36.80555555555556
      },
      {
        "name": "requests",
        "unit": "",
        "plain": {
          "median": 72,
          "p25": 72,
          "p75": 72,
          "cv": 0,
          "max": 72
        },
        "preload": {
          "median": 72,
          "p25": 72,
          "p75": 72,
          "cv": 0,
          "max": 72
        },
        "change": 0,
        "low": 0,
        "high": 0
      },
      {
        "name": "transferred",
        "unit": "kB",
        "plain": {
          "median": 292.508,
          "p25": 292.508,
          "p75": 292.508,
          "cv": 3.9361363135344326e-14,
          "max": 292.508
        },
        "preload": {
          "median": 293.211,
          "p25": 293.211,
          "p75": 293.211,
          "cv": 3.9266990692686485e-14,
          "max": 293.211
        },
        "change": 0.24033530706853537,
        "low": 0.24033530706853537,
        "high": 0.24033530706853537
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 8,
          "p25": 8,
          "p75": 8,
          "cv": 1.9702664549335696,
          "max": 9
        },
        "preload": {
          "median": 3,
          "p25": 3,
          "p75": 3,
          "cv": 0,
          "max": 3
        },
        "change": -62.5,
        "low": -62.5,
        "high": -62.5
      }
    ]
  },
  {
    "date": "2026-12-10",
    "commit": "7fd478b",
    "browser": "Chrome/158.0.8127.88",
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
          "median": 1117.8000000000466,
          "p25": 1115.8500000000931,
          "p75": 1120.3000000000466,
          "cv": 0.3583732019181687,
          "max": 1127.4000000001397
        },
        "preload": {
          "median": 604.5,
          "p25": 602.5250000000233,
          "p75": 606.3250000001863,
          "cv": 0.8321874126102969,
          "max": 625.6000000000931
        },
        "change": -45.920558239401075,
        "low": -46.04580425834815,
        "high": -45.78636607623356
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 1024,
          "p25": 1024,
          "p75": 1028,
          "cv": 0.40175475584174175,
          "max": 1032
        },
        "preload": {
          "median": 512,
          "p25": 508,
          "p75": 516,
          "cv": 1.0665824638850225,
          "max": 532
        },
        "change": -50,
        "low": -50.390625,
        "high": -49.8046875
      },
      {
        "name": "requests",
        "unit": "",
        "plain": {
          "median": 72,
          "p25": 72,
          "p75": 72,
          "cv": 0,
          "max": 72
        },
        "preload": {
          "median": 72,
          "p25": 72,
          "p75": 72,
          "cv": 0,
          "max": 72
        },
        "change": 0,
        "low": 0,
        "high": 0
      },
      {
        "name": "transferred",
        "unit": "kB",
        "plain": {
          "median": 292.508,
          "p25": 292.508,
          "p75": 292.508,
          "cv": 3.9361363135344326e-14,
          "max": 292.508
        },
        "preload": {
          "median": 293.211,
          "p25": 293.211,
          "p75": 293.211,
          "cv": 3.9266990692686485e-14,
          "max": 293.211
        },
        "change": 0.24033530706853537,
        "low": 0.24033530706853537,
        "high": 0.24033530706853537
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 8,
          "p25": 8,
          "p75": 8,
          "cv": 4.437058715825637,
          "max": 9
        },
        "preload": {
          "median": 3,
          "p25": 3,
          "p75": 3,
          "cv": 0,
          "max": 3
        },
        "change": -62.5,
        "low": -62.5,
        "high": -62.5
      }
    ]
  },
  {
    "date": "2026-12-10",
    "commit": "7fd478b",
    "browser": "Chrome/158.0.8127.88",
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
          "median": 1730.3999999999069,
          "p25": 1727.800000000163,
          "p75": 1732.4250000002794,
          "cv": 0.20628232558683776,
          "max": 1740.5
        },
        "preload": {
          "median": 1594.1000000000931,
          "p25": 1591.1749999998137,
          "p75": 1596.425000000163,
          "cv": 0.273392576711324,
          "max": 1607.8999999999069
        },
        "change": -7.8767914932860075,
        "low": -7.980813684689872,
        "high": -7.769879796590008
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 1640,
          "p25": 1636,
          "p75": 1640,
          "cv": 0.20681037642538208,
          "max": 1648
        },
        "preload": {
          "median": 1500,
          "p25": 1496,
          "p75": 1504,
          "cv": 0.3279631255932168,
          "max": 1516
        },
        "change": -8.536585365853659,
        "low": -8.536585365853659,
        "high": -8.048780487804878
      },
      {
        "name": "requests",
        "unit": "",
        "plain": {
          "median": 72,
          "p25": 72,
          "p75": 72,
          "cv": 0,
          "max": 72
        },
        "preload": {
          "median": 72,
          "p25": 72,
          "p75": 72,
          "cv": 0,
          "max": 72
        },
        "change": 0,
        "low": 0,
        "high": 0
      },
      {
        "name": "transferred",
        "unit": "kB",
        "plain": {
          "median": 292.508,
          "p25": 292.508,
          "p75": 292.508,
          "cv": 3.9361363135344326e-14,
          "max": 292.508
        },
        "preload": {
          "median": 293.211,
          "p25": 293.211,
          "p75": 293.211,
          "cv": 3.9266990692686485e-14,
          "max": 293.211
        },
        "change": 0.24033530706853537,
        "low": 0.24033530706853537,
        "high": 0.24033530706853537
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 12,
          "p25": 12,
          "p75": 12,
          "cv": 0,
          "max": 12
        },
        "preload": {
          "median": 3,
          "p25": 3,
          "p75": 3,
          "cv": 0,
          "max": 3
        },
        "change": -75,
        "low": -75,
        "high": -75
      }
    ]
  },
  {
    "date": "2026-12-10",
    "commit": "7fd478b",
    "browser": "Chrome/158.0.8127.88",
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
          "median": 206.25,
          "p25": 198.5999999998603,
          "p75": 211.97499999997672,
          "cv": 4.445261566783626,
          "max": 223.60000000009313
        },
        "preload": {
          "median": 188.6500000001397,
          "p25": 182.90000000002328,
          "p75": 193.37499999976717,
          "cv": 7.2465338620039885,
          "max": 260.20000000018626
        },
        "change": -8.5333333332656,
        "low": -11.200000000045154,
        "high": -6.206060606196071
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 216,
          "p25": 208,
          "p75": 220,
          "cv": 4.163535288198344,
          "max": 236
        },
        "preload": {
          "median": 196,
          "p25": 192,
          "p75": 201,
          "cv": 6.723713270948458,
          "max": 268
        },
        "change": -9.25925925925926,
        "low": -9.25925925925926,
        "high": -5.555555555555555
      },
      {
        "name": "requests",
        "unit": "",
        "plain": {
          "median": 72,
          "p25": 72,
          "p75": 72,
          "cv": 0,
          "max": 72
        },
        "preload": {
          "median": 72,
          "p25": 72,
          "p75": 72,
          "cv": 0,
          "max": 72
        },
        "change": 0,
        "low": 0,
        "high": 0
      },
      {
        "name": "transferred",
        "unit": "kB",
        "plain": {
          "median": 292.508,
          "p25": 292.508,
          "p75": 292.508,
          "cv": 3.9361363135344326e-14,
          "max": 292.508
        },
        "preload": {
          "median": 293.211,
          "p25": 293.211,
          "p75": 293.211,
          "cv": 3.9266990692686485e-14,
          "max": 293.211
        },
        "change": 0.24033530706853537,
        "low": 0.24033530706853537,
        "high": 0.24033530706853537
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 50,
          "p25": 47.75,
          "p75": 52,
          "cv": 8.6051885932367,
          "max": 62
        },
        "preload": {
          "median": 38,
          "p25": 36,
          "p75": 40.25,
          "cv": 13.534315544568448,
          "max": 60
        },
        "change": -24,
        "low": -28,
        "high": -20
      }
    ]
  },
  {
    "date": "2026-12-10",
    "commit": "7fd478b",
    "browser": "Chrome/158.0.8127.88",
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
          "median": 474,
          "p25": 473.17499999981374,
          "p75": 475.125,
          "cv": 0.3069792458022102,
          "max": 478.29999999981374
        },
        "preload": {
          "median": 286.55000000004657,
          "p25": 282.69999999995343,
          "p75": 290.0999999999767,
          "cv": 2.7757712170350013,
          "max": 322.60000000009313
        },
        "change": -39.54641350209988,
        "low": -40.0210970464528,
        "high": -39.050369198235856
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 432,
          "p25": 432,
          "p75": 432,
          "cv": 0.5341929683229368,
          "max": 436
        },
        "preload": {
          "median": 244,
          "p25": 240,
          "p75": 248,
          "cv": 3.354804222313371,
          "max": 280
        },
        "change": -43.51851851851852,
        "low": -44.44444444444444,
        "high": -42.592592592592595
      },
      {
        "name": "requests",
        "unit": "",
        "plain": {
          "median": 72,
          "p25": 72,
          "p75": 72,
          "cv": 0,
          "max": 72
        },
        "preload": {
          "median": 72,
          "p25": 72,
          "p75": 72,
          "cv": 0,
          "max": 72
        },
        "change": 0,
        "low": 0,
        "high": 0
      },
      {
        "name": "transferred",
        "unit": "kB",
        "plain": {
          "median": 6.943,
          "p25": 6.943,
          "p75": 6.943,
          "cv": 5.182159012671615e-14,
          "max": 6.943
        },
        "preload": {
          "median": 6.943,
          "p25": 6.943,
          "p75": 6.943,
          "cv": 5.182159012671615e-14,
          "max": 6.943
        },
        "change": 0,
        "low": 0,
        "high": 0
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 6,
          "p25": 6,
          "p75": 6,
          "cv": 0,
          "max": 6
        },
        "preload": {
          "median": 3,
          "p25": 3,
          "p75": 3,
          "cv": 0,
          "max": 3
        },
        "change": -50,
        "low": -50,
        "high": -50
      }
    ]
  }
];

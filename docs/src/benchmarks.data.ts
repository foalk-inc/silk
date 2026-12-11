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
    "date": "2026-12-11",
    "commit": "35bc950",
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
          "median": 322.94999999995343,
          "p25": 318.79999999993015,
          "p75": 329.07500000006985,
          "cv": 2.5106392750909343,
          "max": 338.80000000004657
        },
        "preload": {
          "median": 243.55000000016298,
          "p25": 235.35000000003492,
          "p75": 252.07500000001164,
          "cv": 4.603257721613679,
          "max": 265.9000000001397
        },
        "change": -24.58584920260161,
        "low": -26.521133302451915,
        "high": -23.115033286897056
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 314,
          "p25": 308,
          "p75": 320,
          "cv": 2.489120933143576,
          "max": 336
        },
        "preload": {
          "median": 232,
          "p25": 228,
          "p75": 240,
          "cv": 4.821262749550582,
          "max": 256
        },
        "change": -26.11464968152866,
        "low": -26.751592356687897,
        "high": -22.929936305732483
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
          "median": 127.659,
          "p25": 127.659,
          "p75": 127.659,
          "cv": 1.1273699472807728e-14,
          "max": 127.659
        },
        "preload": {
          "median": 128.187,
          "p25": 128.187,
          "p75": 128.187,
          "cv": 6.736357981694691e-14,
          "max": 128.187
        },
        "change": 0.41360186120837994,
        "low": 0.41360186120837994,
        "high": 0.41360186120837994
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 8,
          "p25": 7,
          "p75": 8,
          "cv": 8.985186709222145,
          "max": 9
        },
        "preload": {
          "median": 3,
          "p25": 3,
          "p75": 4,
          "cv": 14.419280344467099,
          "max": 4
        },
        "change": -62.5,
        "low": -62.5,
        "high": -56.25
      }
    ]
  },
  {
    "date": "2026-12-11",
    "commit": "35bc950",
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
          "median": 542.1500000000233,
          "p25": 538.8250000000116,
          "p75": 545.0499999999884,
          "cv": 1.27678351200461,
          "max": 571.9000000001397
        },
        "preload": {
          "median": 322.5999999999767,
          "p25": 313.27499999990687,
          "p75": 330.125,
          "cv": 3.6980381305942815,
          "max": 350
        },
        "change": -40.49617264595354,
        "low": -41.25242091674446,
        "high": -39.50936087799698
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 500,
          "p25": 500,
          "p75": 504,
          "cv": 1.4937776845942115,
          "max": 536
        },
        "preload": {
          "median": 288,
          "p25": 280,
          "p75": 296,
          "cv": 4.326386792996952,
          "max": 316
        },
        "change": -42.4,
        "low": -44,
        "high": -41.6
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
          "median": 127.659,
          "p25": 127.659,
          "p75": 127.659,
          "cv": 1.1273699472807728e-14,
          "max": 127.659
        },
        "preload": {
          "median": 128.187,
          "p25": 128.187,
          "p75": 128.187,
          "cv": 6.736357981694691e-14,
          "max": 128.187
        },
        "change": 0.41360186120837994,
        "low": 0.41360186120837994,
        "high": 0.41360186120837994
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 8,
          "p25": 8,
          "p75": 8,
          "cv": 0,
          "max": 8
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
    "date": "2026-12-11",
    "commit": "35bc950",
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
          "median": 932.5,
          "p25": 928.2000000000698,
          "p75": 936.0750000000116,
          "cv": 0.5109415151235078,
          "max": 942.6999999999534
        },
        "preload": {
          "median": 464.0999999999767,
          "p25": 458.17499999987194,
          "p75": 471.7499999999418,
          "cv": 2.0096578021248055,
          "max": 486.19999999995343
        },
        "change": -50.23056300268346,
        "low": -50.65951742626347,
        "high": -49.597855227882036
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 844,
          "p25": 836,
          "p75": 844,
          "cv": 0.6361468108099207,
          "max": 852
        },
        "preload": {
          "median": 378,
          "p25": 371,
          "p75": 381,
          "cv": 2.5025612418542424,
          "max": 404
        },
        "change": -55.21327014218009,
        "low": -55.45023696682465,
        "high": -54.502369668246445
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
          "median": 127.659,
          "p25": 127.659,
          "p75": 127.659,
          "cv": 1.1273699472807728e-14,
          "max": 127.659
        },
        "preload": {
          "median": 128.187,
          "p25": 128.187,
          "p75": 128.187,
          "cv": 6.736357981694691e-14,
          "max": 128.187
        },
        "change": 0.41360186120837994,
        "low": 0.41360186120837994,
        "high": 0.41360186120837994
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 8,
          "p25": 8,
          "p75": 8,
          "cv": 0,
          "max": 8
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
    "date": "2026-12-11",
    "commit": "35bc950",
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
          "median": 1424.0999999999767,
          "p25": 1421.5500000000466,
          "p75": 1427.625,
          "cv": 0.28399728669463925,
          "max": 1436.6999999999534
        },
        "preload": {
          "median": 1192.2999999999302,
          "p25": 1189.850000000035,
          "p75": 1194.4249999999884,
          "cv": 0.35229058453390255,
          "max": 1203
        },
        "change": -16.276946843624067,
        "low": -16.459518292248486,
        "high": -16.157573204135726
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 1332,
          "p25": 1332,
          "p75": 1336,
          "cv": 0.3110531874580667,
          "max": 1344
        },
        "preload": {
          "median": 1100,
          "p25": 1100,
          "p75": 1104,
          "cv": 0.39370744185061457,
          "max": 1112
        },
        "change": -17.41741741741742,
        "low": -17.71771771771772,
        "high": -17.117117117117118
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
          "median": 127.659,
          "p25": 127.659,
          "p75": 127.659,
          "cv": 1.1273699472807728e-14,
          "max": 127.659
        },
        "preload": {
          "median": 128.187,
          "p25": 128.187,
          "p75": 128.187,
          "cv": 6.736357981694691e-14,
          "max": 128.187
        },
        "change": 0.41360186120837994,
        "low": 0.41360186120837994,
        "high": 0.41360186120837994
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
    "date": "2026-12-11",
    "commit": "35bc950",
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
          "median": 179.45000000006985,
          "p25": 173.57500000006985,
          "p75": 185.7500000000582,
          "cv": 6.845729183628047,
          "max": 234.29999999981374
        },
        "preload": {
          "median": 169.44999999995343,
          "p25": 162.625,
          "p75": 173.49999999988358,
          "cv": 5.689568626113678,
          "max": 203.19999999995343
        },
        "change": -5.572582892233226,
        "low": -8.024519364737023,
        "high": -3.510727222092011
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 196,
          "p25": 188,
          "p75": 201,
          "cv": 7.144228423065486,
          "max": 264
        },
        "preload": {
          "median": 184,
          "p25": 180,
          "p75": 188,
          "cv": 5.421324622236763,
          "max": 220
        },
        "change": -6.122448979591836,
        "low": -8.16326530612245,
        "high": -3.061224489795918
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
          "median": 127.659,
          "p25": 127.659,
          "p75": 127.659,
          "cv": 1.1273699472807728e-14,
          "max": 127.659
        },
        "preload": {
          "median": 128.187,
          "p25": 128.187,
          "p75": 128.187,
          "cv": 6.736357981694691e-14,
          "max": 128.187
        },
        "change": 0.41360186120837994,
        "low": 0.41360186120837994,
        "high": 0.41360186120837994
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 44,
          "p25": 41.75,
          "p75": 46,
          "cv": 6.842479635105179,
          "max": 50
        },
        "preload": {
          "median": 39,
          "p25": 37,
          "p75": 41,
          "cv": 9.45889988161561,
          "max": 51
        },
        "change": -11.363636363636363,
        "low": -15.909090909090908,
        "high": -6.818181818181818
      }
    ]
  },
  {
    "date": "2026-12-11",
    "commit": "35bc950",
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
          "median": 230.35000000020955,
          "p25": 228.59999999997672,
          "p75": 232.84999999997672,
          "cv": 2.9851506129430483,
          "max": 266.39999999990687
        },
        "preload": {
          "median": 229.94999999995343,
          "p25": 225.95000000001164,
          "p75": 232.875,
          "cv": 2.2129862451050757,
          "max": 243.70000000018626
        },
        "change": -0.17364879542250916,
        "low": -1.5628391578436152,
        "high": 0.455828087511552
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 192,
          "p25": 188,
          "p75": 196,
          "cv": 4.341164947296726,
          "max": 236
        },
        "preload": {
          "median": 194,
          "p25": 188,
          "p75": 196,
          "cv": 3.33479536202525,
          "max": 212
        },
        "change": 1.0416666666666667,
        "low": -2.0833333333333335,
        "high": 2.0833333333333335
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
          "median": 0.919,
          "p25": 0.919,
          "p75": 0.919,
          "cv": 1.2234674246796466e-14,
          "max": 0.919
        },
        "preload": {
          "median": 0.919,
          "p25": 0.919,
          "p75": 0.919,
          "cv": 1.2234674246796466e-14,
          "max": 0.919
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

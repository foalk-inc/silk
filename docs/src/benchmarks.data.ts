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
    "commit": "8197852",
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
          "median": 565.6500000000233,
          "p25": 561.2000000000116,
          "p75": 572.3500000000349,
          "cv": 1.621764331743883,
          "max": 594
        },
        "preload": {
          "median": 498.9000000000233,
          "p25": 492.67499999995925,
          "p75": 504.85000000009313,
          "cv": 2.5023298201333244,
          "max": 533.6999999999534
        },
        "change": -11.80058339962826,
        "low": -12.861309997337363,
        "high": -11.190665605947583
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 552,
          "p25": 548,
          "p75": 560,
          "cv": 1.7355655489118136,
          "max": 584
        },
        "preload": {
          "median": 484,
          "p25": 479,
          "p75": 492,
          "cv": 2.6437840713049168,
          "max": 520
        },
        "change": -12.318840579710145,
        "low": -13.043478260869565,
        "high": -11.231884057971014
      },
      {
        "name": "requests",
        "unit": "",
        "plain": {
          "median": 68,
          "p25": 68,
          "p75": 68,
          "cv": 0,
          "max": 68
        },
        "preload": {
          "median": 68,
          "p25": 68,
          "p75": 68,
          "cv": 0,
          "max": 68
        },
        "change": 0,
        "low": 0,
        "high": 0
      },
      {
        "name": "transferred",
        "unit": "kB",
        "plain": {
          "median": 847.36,
          "p25": 847.36,
          "p75": 847.36,
          "cv": 4.07625340162149e-14,
          "max": 847.36
        },
        "preload": {
          "median": 857.263,
          "p25": 857.263,
          "p75": 857.263,
          "cv": 4.0291650081690085e-14,
          "max": 857.263
        },
        "change": 1.168688632930516,
        "low": 1.168688632930516,
        "high": 1.168688632930516
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 16,
          "p25": 16,
          "p75": 16,
          "cv": 3.3006303964632013,
          "max": 17
        },
        "preload": {
          "median": 3,
          "p25": 3,
          "p75": 3,
          "cv": 7.23676812666073,
          "max": 4
        },
        "change": -81.25,
        "low": -81.25,
        "high": -81.25
      }
    ]
  },
  {
    "date": "2026-12-10",
    "commit": "8197852",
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
          "median": 827,
          "p25": 823.0500000000466,
          "p75": 831.6499999999942,
          "cv": 0.9514191592523573,
          "max": 851.0999999999767
        },
        "preload": {
          "median": 617.9000000000815,
          "p25": 612.4750000000058,
          "p75": 629.8499999999767,
          "cv": 1.883750491068923,
          "max": 652.8000000000466
        },
        "change": -25.284159613049397,
        "low": -25.792019347036078,
        "high": -24.153567110050354
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 782,
          "p25": 780,
          "p75": 788,
          "cv": 1.0247837097465822,
          "max": 804
        },
        "preload": {
          "median": 574,
          "p25": 568,
          "p75": 585,
          "cv": 2.097153963060667,
          "max": 608
        },
        "change": -26.59846547314578,
        "low": -27.10997442455243,
        "high": -25.319693094629155
      },
      {
        "name": "requests",
        "unit": "",
        "plain": {
          "median": 68,
          "p25": 68,
          "p75": 68,
          "cv": 0,
          "max": 68
        },
        "preload": {
          "median": 68,
          "p25": 68,
          "p75": 68,
          "cv": 0,
          "max": 68
        },
        "change": 0,
        "low": 0,
        "high": 0
      },
      {
        "name": "transferred",
        "unit": "kB",
        "plain": {
          "median": 847.36,
          "p25": 847.36,
          "p75": 847.36,
          "cv": 4.07625340162149e-14,
          "max": 847.36
        },
        "preload": {
          "median": 857.263,
          "p25": 857.263,
          "p75": 857.263,
          "cv": 4.0291650081690085e-14,
          "max": 857.263
        },
        "change": 1.168688632930516,
        "low": 1.168688632930516,
        "high": 1.168688632930516
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 10,
          "p25": 9,
          "p75": 10,
          "cv": 6.934726937726338,
          "max": 11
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
        "high": -60
      }
    ]
  },
  {
    "date": "2026-12-10",
    "commit": "8197852",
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
          "median": 1249.9000000000233,
          "p25": 1245.9999999999418,
          "p75": 1255.225000000035,
          "cv": 0.9368514264841445,
          "max": 1286.1999999999534
        },
        "preload": {
          "median": 815.25,
          "p25": 811.0500000000466,
          "p75": 820.9499999999534,
          "cv": 1.0876428313147752,
          "max": 833.9000000001397
        },
        "change": -34.77478198255982,
        "low": -35.12280982480396,
        "high": -34.41875350028474
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 1156,
          "p25": 1151,
          "p75": 1160,
          "cv": 1.0379035407870847,
          "max": 1188
        },
        "preload": {
          "median": 720,
          "p25": 716,
          "p75": 728,
          "cv": 1.209941519902935,
          "max": 740
        },
        "change": -37.71626297577855,
        "low": -38.062283737024224,
        "high": -37.37024221453287
      },
      {
        "name": "requests",
        "unit": "",
        "plain": {
          "median": 68,
          "p25": 68,
          "p75": 68,
          "cv": 0,
          "max": 68
        },
        "preload": {
          "median": 68,
          "p25": 68,
          "p75": 68,
          "cv": 0,
          "max": 68
        },
        "change": 0,
        "low": 0,
        "high": 0
      },
      {
        "name": "transferred",
        "unit": "kB",
        "plain": {
          "median": 847.36,
          "p25": 847.36,
          "p75": 847.36,
          "cv": 4.07625340162149e-14,
          "max": 847.36
        },
        "preload": {
          "median": 857.263,
          "p25": 857.263,
          "p75": 857.263,
          "cv": 4.0291650081690085e-14,
          "max": 857.263
        },
        "change": 1.168688632930516,
        "low": 1.168688632930516,
        "high": 1.168688632930516
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 9,
          "p25": 8,
          "p75": 9,
          "cv": 5.684525656179248,
          "max": 9
        },
        "preload": {
          "median": 3,
          "p25": 3,
          "p75": 3,
          "cv": 0,
          "max": 3
        },
        "change": -66.66666666666667,
        "low": -66.66666666666667,
        "high": -55.55555555555556
      }
    ]
  },
  {
    "date": "2026-12-10",
    "commit": "8197852",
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
          "median": 1749.1499999999069,
          "p25": 1746.6999999999534,
          "p75": 1751.950000000128,
          "cv": 0.18894988019016906,
          "max": 1755.8000000000466
        },
        "preload": {
          "median": 1583.4499999999534,
          "p25": 1581.125,
          "p75": 1586.9500000000698,
          "cv": 0.2622871564124403,
          "max": 1595.2000000001863
        },
        "change": -9.473172683872868,
        "low": -9.638967498505108,
        "high": -9.341680244698598
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 1654,
          "p25": 1652,
          "p75": 1656,
          "cv": 0.21073810949183808,
          "max": 1660
        },
        "preload": {
          "median": 1488,
          "p25": 1484,
          "p75": 1492,
          "cv": 0.3146370641609409,
          "max": 1500
        },
        "change": -10.036275695284159,
        "low": -10.157194679564691,
        "high": -9.673518742442564
      },
      {
        "name": "requests",
        "unit": "",
        "plain": {
          "median": 68,
          "p25": 68,
          "p75": 68,
          "cv": 0,
          "max": 68
        },
        "preload": {
          "median": 68,
          "p25": 68,
          "p75": 68,
          "cv": 0,
          "max": 68
        },
        "change": 0,
        "low": 0,
        "high": 0
      },
      {
        "name": "transferred",
        "unit": "kB",
        "plain": {
          "median": 847.36,
          "p25": 847.36,
          "p75": 847.36,
          "cv": 4.07625340162149e-14,
          "max": 847.36
        },
        "preload": {
          "median": 857.263,
          "p25": 857.263,
          "p75": 857.263,
          "cv": 4.0291650081690085e-14,
          "max": 857.263
        },
        "change": 1.168688632930516,
        "low": 1.168688632930516,
        "high": 1.168688632930516
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 11,
          "p25": 11,
          "p75": 11,
          "cv": 3.3329058556662607,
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
    "commit": "8197852",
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
          "median": 130.5,
          "p25": 126.67499999987194,
          "p75": 134.82499999989523,
          "cv": 4.3354092340298225,
          "max": 145.89999999990687
        },
        "preload": {
          "median": 123.30000000004657,
          "p25": 116.52500000002328,
          "p75": 127.42500000004657,
          "cv": 11.398549640592487,
          "max": 145.10000000009313
        },
        "change": -5.517241379274662,
        "low": -8.697318007558017,
        "high": -2.9118773946672376
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 140,
          "p25": 136,
          "p75": 144,
          "cv": 4.875751198940667,
          "max": 156
        },
        "preload": {
          "median": 132,
          "p25": 131,
          "p75": 136,
          "cv": 4.782830531707781,
          "max": 156
        },
        "change": -5.714285714285714,
        "low": -8.571428571428571,
        "high": -1.4285714285714286
      },
      {
        "name": "requests",
        "unit": "",
        "plain": {
          "median": 68,
          "p25": 68,
          "p75": 68,
          "cv": 0,
          "max": 68
        },
        "preload": {
          "median": 68,
          "p25": 68,
          "p75": 68,
          "cv": 0,
          "max": 68
        },
        "change": 0,
        "low": 0,
        "high": 0
      },
      {
        "name": "transferred",
        "unit": "kB",
        "plain": {
          "median": 847.36,
          "p25": 847.36,
          "p75": 847.36,
          "cv": 4.07625340162149e-14,
          "max": 847.36
        },
        "preload": {
          "median": 857.263,
          "p25": 857.263,
          "p75": 857.263,
          "cv": 4.0291650081690085e-14,
          "max": 857.263
        },
        "change": 1.168688632930516,
        "low": 1.168688632930516,
        "high": 1.168688632930516
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 42.5,
          "p25": 40,
          "p75": 45,
          "cv": 8.952910343768416,
          "max": 52
        },
        "preload": {
          "median": 30,
          "p25": 28,
          "p75": 34,
          "cv": 16.711901395454312,
          "max": 47
        },
        "change": -29.41176470588235,
        "low": -32.94117647058823,
        "high": -22.352941176470587
      }
    ]
  }
];

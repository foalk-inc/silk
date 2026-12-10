// Generated from the -json output of bench/worktree; see the Benchmarks page.
export interface Median {
  readonly checkoutMs: number;
  readonly installMs: number;
  readonly serverMs: number;
  readonly pageMs: number;
  readonly totalMs: number;
  readonly files: number;
  readonly bytes: number;
}

export interface Single {
  readonly tool: string;
  readonly cache: string;
  readonly runs: number;
  readonly median: Median;
  readonly totalCV: number;
  readonly totalMaxMs: number;
}

export interface AtOnce {
  readonly tool: string;
  readonly worktrees: number;
  readonly runs: number;
  readonly totalMs: number;
  readonly totalCV: number;
  readonly totalMaxMs: number;
  readonly files: number;
  readonly bytes: number;
  readonly cacheBytes: number;
}

export interface Worktrees {
  readonly date: string;
  readonly commit: string;
  readonly browser: string;
  readonly machine: string;
  readonly single: readonly Single[];
  readonly atOnce: readonly AtOnce[];
  readonly versions: readonly string[];
}

export const worktrees: Worktrees = {
  "date": "2026-12-10",
  "commit": "7080281",
  "browser": "Chrome/158.0.8127.107",
  "machine": "linux/amd64, 4 cpus",
  "single": [
    {
      "tool": "udone",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 5.2062,
        "installMs": 0,
        "serverMs": 1643.359823,
        "pageMs": 131.39999999999418,
        "totalMs": 1774.9535219999943,
        "files": 7,
        "bytes": 12505
      },
      "totalCV": 5.327510114289186,
      "totalMaxMs": 2145.493877000009
    },
    {
      "tool": "udone",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 5.891866,
        "installMs": 0,
        "serverMs": 65.795369,
        "pageMs": 127.20000000001164,
        "totalMs": 198.51927800001164,
        "files": 7,
        "bytes": 12505
      },
      "totalCV": 3.637234126281799,
      "totalMaxMs": 212.46150799999998
    },
    {
      "tool": "vite+npm",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 4.814064,
        "installMs": 865.627565,
        "serverMs": 208.489114,
        "pageMs": 184.19999999998254,
        "totalMs": 1264.9520330000057,
        "files": 387,
        "bytes": 83122017
      },
      "totalCV": 1.676127112333041,
      "totalMaxMs": 1302.7323349999883
    },
    {
      "tool": "vite+npm",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 5.382821,
        "installMs": 574.088462,
        "serverMs": 202.124833,
        "pageMs": 190.29999999998836,
        "totalMs": 974.2295009999825,
        "files": 387,
        "bytes": 83122018
      },
      "totalCV": 3.0889677862569966,
      "totalMaxMs": 1062.4682660000058
    },
    {
      "tool": "vite+pnpm",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 4.797054,
        "installMs": 900.108238,
        "serverMs": 207.783743,
        "pageMs": 174.70000000001164,
        "totalMs": 1277.118564000035,
        "files": 395,
        "bytes": 2837507
      },
      "totalCV": 3.5163638043050693,
      "totalMaxMs": 1417.2404470000001
    },
    {
      "tool": "vite+pnpm",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 5.067155,
        "installMs": 312.562033,
        "serverMs": 204.225839,
        "pageMs": 173.10000000003492,
        "totalMs": 697.8477819999534,
        "files": 395,
        "bytes": 2837507
      },
      "totalCV": 5.517946355641284,
      "totalMaxMs": 833.1201379999884
    },
    {
      "tool": "vite+bun",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 4.813842,
        "installMs": 168.185346,
        "serverMs": 199.944449,
        "pageMs": 187,
        "totalMs": 564.722032,
        "files": 386,
        "bytes": 2805041
      },
      "totalCV": 6.510374508161964,
      "totalMaxMs": 653.2583299999651
    },
    {
      "tool": "vite+bun",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 5.241209,
        "installMs": 6.897555,
        "serverMs": 203.985126,
        "pageMs": 185.39999999996508,
        "totalMs": 402.9486939999651,
        "files": 386,
        "bytes": 2805041
      },
      "totalCV": 3.619838318660636,
      "totalMaxMs": 421.74584400000003
    },
    {
      "tool": "vite+deno",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 4.753947,
        "installMs": 277.558329,
        "serverMs": 205.244532,
        "pageMs": 188.90000000002328,
        "totalMs": 679.9140009999884,
        "files": 409,
        "bytes": 2808576
      },
      "totalCV": 5.042190801699563,
      "totalMaxMs": 788.8574679999651
    },
    {
      "tool": "vite+deno",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 5.155806,
        "installMs": 11.774703,
        "serverMs": 205.768909,
        "pageMs": 188.40000000002328,
        "totalMs": 410.52708000002326,
        "files": 409,
        "bytes": 2808576
      },
      "totalCV": 5.530750573504507,
      "totalMaxMs": 464.49443100002327
    }
  ],
  "atOnce": [
    {
      "tool": "udone",
      "worktrees": 10,
      "totalMs": 1024.8817800000058,
      "files": 70,
      "bytes": 125050,
      "runs": 5,
      "totalCV": 3.194318124089267,
      "totalMaxMs": 1076.3717080000233,
      "cacheBytes": 18935319
    },
    {
      "tool": "vite+npm",
      "worktrees": 10,
      "totalMs": 5022.427368999983,
      "files": 3870,
      "bytes": 831220160,
      "runs": 5,
      "totalCV": 5.401718548882007,
      "totalMaxMs": 5375.654665999994,
      "cacheBytes": 30394568
    },
    {
      "tool": "vite+pnpm",
      "worktrees": 10,
      "totalMs": 3718.6367220000116,
      "files": 3950,
      "bytes": 28374570,
      "runs": 5,
      "totalCV": 3.4419700523984544,
      "totalMaxMs": 3876.585907999988,
      "cacheBytes": 80298514
    },
    {
      "tool": "vite+bun",
      "worktrees": 10,
      "totalMs": 1997.5730099999766,
      "files": 3860,
      "bytes": 28050390,
      "runs": 5,
      "totalCV": 6.4511297568299835,
      "totalMaxMs": 2252.4342029999884,
      "cacheBytes": 80287021
    },
    {
      "tool": "vite+deno",
      "worktrees": 10,
      "totalMs": 2234.1326060000347,
      "files": 4090,
      "bytes": 28085740,
      "runs": 5,
      "totalCV": 1.2596929998803537,
      "totalMaxMs": 2276.856256999965,
      "cacheBytes": 80315693
    }
  ],
  "versions": [
    "node v22.14.0",
    "npm 10.9.2",
    "pnpm 10.18.2",
    "bun 1.3.14",
    "deno deno 2.9.4 (stable, release, x86_64-unknown-linux-gnu)\nv8 15.0.245.2-rusty\ntypescript 6.0.3",
    "git git version 2.56.1"
  ]
};

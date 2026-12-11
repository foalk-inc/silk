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
  "date": "2026-12-11",
  "commit": "35bc950",
  "browser": "Chrome/158.0.8127.88",
  "machine": "linux/amd64, 4 cpus",
  "single": [
    {
      "tool": "udone",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 6.406832,
        "installMs": 0,
        "serverMs": 2059.565746,
        "pageMs": 166.39999999999418,
        "totalMs": 2237.645947,
        "files": 8,
        "bytes": 13794
      },
      "totalCV": 7.2792102381757084,
      "totalMaxMs": 2848.7411040000056
    },
    {
      "tool": "udone",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 8.921334,
        "installMs": 0,
        "serverMs": 93.465711,
        "pageMs": 151.79999999998836,
        "totalMs": 252.49155499998835,
        "files": 8,
        "bytes": 13794
      },
      "totalCV": 6.182467197863859,
      "totalMaxMs": 295.66118600001164
    },
    {
      "tool": "vite+npm",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 6.340733,
        "installMs": 1227.989991,
        "serverMs": 282.474725,
        "pageMs": 255.79999999998836,
        "totalMs": 1778.1392190000115,
        "files": 387,
        "bytes": 83122017
      },
      "totalCV": 1.4572504717923758,
      "totalMaxMs": 1836.4914619999886
    },
    {
      "tool": "vite+npm",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 7.112008,
        "installMs": 817.843386,
        "serverMs": 281.2046,
        "pageMs": 270.5999999999767,
        "totalMs": 1380.2693959999767,
        "files": 387,
        "bytes": 83122018
      },
      "totalCV": 2.3256574753037285,
      "totalMaxMs": 1436.850336
    },
    {
      "tool": "vite+pnpm",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 6.508348,
        "installMs": 1078.89421,
        "serverMs": 287.771349,
        "pageMs": 270.5,
        "totalMs": 1637.4048329999882,
        "files": 395,
        "bytes": 2837507
      },
      "totalCV": 2.9013972151017944,
      "totalMaxMs": 1789.3839350000117
    },
    {
      "tool": "vite+pnpm",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 6.872119,
        "installMs": 455.349263,
        "serverMs": 284.356669,
        "pageMs": 268.19999999995343,
        "totalMs": 1015.8611340000233,
        "files": 395,
        "bytes": 2837507
      },
      "totalCV": 3.6869752013537966,
      "totalMaxMs": 1136.9796579999768
    },
    {
      "tool": "vite+bun",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 6.330469,
        "installMs": 199.006587,
        "serverMs": 283.973402,
        "pageMs": 253.39999999996508,
        "totalMs": 749.7947970000116,
        "files": 386,
        "bytes": 2805041
      },
      "totalCV": 3.835880279903428,
      "totalMaxMs": 791.1161269999884
    },
    {
      "tool": "vite+bun",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 6.874189,
        "installMs": 13.004909,
        "serverMs": 279.557509,
        "pageMs": 262.4000000000233,
        "totalMs": 567.8144099999884,
        "files": 386,
        "bytes": 2805041
      },
      "totalCV": 3.816050821830258,
      "totalMaxMs": 586.7866890000349
    },
    {
      "tool": "vite+deno",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 6.247268,
        "installMs": 263.767033,
        "serverMs": 286.237425,
        "pageMs": 257.9000000000233,
        "totalMs": 834.3784300000466,
        "files": 409,
        "bytes": 2808576
      },
      "totalCV": 5.153320531206528,
      "totalMaxMs": 952.344775
    },
    {
      "tool": "vite+deno",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 6.916731,
        "installMs": 17.826686,
        "serverMs": 284.605049,
        "pageMs": 260.9000000000233,
        "totalMs": 568.6111410000233,
        "files": 409,
        "bytes": 2808576
      },
      "totalCV": 2.862512325302116,
      "totalMaxMs": 596.3630230000466
    }
  ],
  "atOnce": [
    {
      "tool": "udone",
      "worktrees": 10,
      "totalMs": 1654.3011620000057,
      "files": 80,
      "bytes": 137940,
      "runs": 5,
      "totalCV": 6.607441922054238,
      "totalMaxMs": 1744.8858220000175,
      "cacheBytes": 30800972
    },
    {
      "tool": "vite+npm",
      "worktrees": 10,
      "totalMs": 7461.964517000011,
      "files": 3870,
      "bytes": 831220160,
      "runs": 5,
      "totalCV": 2.0561063858650037,
      "totalMaxMs": 7649.532503000011,
      "cacheBytes": 30394589
    },
    {
      "tool": "vite+pnpm",
      "worktrees": 10,
      "totalMs": 5736.750717,
      "files": 3950,
      "bytes": 28374570,
      "runs": 5,
      "totalCV": 3.630215279489965,
      "totalMaxMs": 6210.4458690000465,
      "cacheBytes": 80298514
    },
    {
      "tool": "vite+bun",
      "worktrees": 10,
      "totalMs": 3143.8343070000465,
      "files": 3860,
      "bytes": 28050390,
      "runs": 5,
      "totalCV": 5.299519973281344,
      "totalMaxMs": 3481.992046,
      "cacheBytes": 80287021
    },
    {
      "tool": "vite+deno",
      "worktrees": 10,
      "totalMs": 3157.5683640000234,
      "files": 4090,
      "bytes": 28085740,
      "runs": 5,
      "totalCV": 8.083656601428835,
      "totalMaxMs": 3583.450322999953,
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

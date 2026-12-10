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
  "commit": "8197852",
  "browser": "Chrome/158.0.8127.107",
  "machine": "linux/amd64, 4 cpus",
  "single": [
    {
      "tool": "udone",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 5.449819,
        "installMs": 0,
        "serverMs": 1590.37648,
        "pageMs": 113.79999999993015,
        "totalMs": 1708.4126289999535,
        "files": 7,
        "bytes": 10039
      },
      "totalCV": 12.223062359663295,
      "totalMaxMs": 2449.950920999907
    },
    {
      "tool": "udone",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 6.486124,
        "installMs": 0,
        "serverMs": 63.336212,
        "pageMs": 111.5,
        "totalMs": 181.98388800009315,
        "files": 7,
        "bytes": 10039
      },
      "totalCV": 3.759900885596948,
      "totalMaxMs": 200.817741
    },
    {
      "tool": "vite+npm",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 4.448443,
        "installMs": 825.365145,
        "serverMs": 195.372872,
        "pageMs": 173.80000000004657,
        "totalMs": 1191.6737539999535,
        "files": 387,
        "bytes": 83122030
      },
      "totalCV": 2.3311113886610304,
      "totalMaxMs": 1254.207191
    },
    {
      "tool": "vite+npm",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 5.637747,
        "installMs": 552.86524,
        "serverMs": 195.42011,
        "pageMs": 176,
        "totalMs": 929.74999,
        "files": 387,
        "bytes": 83122031
      },
      "totalCV": 2.5969637519499953,
      "totalMaxMs": 977.5531420000001
    },
    {
      "tool": "vite+pnpm",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 4.562489,
        "installMs": 868.843766,
        "serverMs": 195.54402,
        "pageMs": 172.40000000002328,
        "totalMs": 1244.8860119999536,
        "files": 395,
        "bytes": 2837569
      },
      "totalCV": 1.29638939491997,
      "totalMaxMs": 1274.1248930000697
    },
    {
      "tool": "vite+pnpm",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 4.882897,
        "installMs": 295.784043,
        "serverMs": 197.838724,
        "pageMs": 161.30000000004657,
        "totalMs": 667.3175030000466,
        "files": 395,
        "bytes": 2837569
      },
      "totalCV": 2.7192750575541615,
      "totalMaxMs": 696.0539759999999
    },
    {
      "tool": "vite+bun",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 4.641979,
        "installMs": 165.019973,
        "serverMs": 196.117138,
        "pageMs": 170.19999999995343,
        "totalMs": 533.797284,
        "files": 386,
        "bytes": 2805054
      },
      "totalCV": 6.09964438101262,
      "totalMaxMs": 644.1243529999999
    },
    {
      "tool": "vite+bun",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 4.938109,
        "installMs": 6.499453,
        "serverMs": 195.193134,
        "pageMs": 182.30000000004657,
        "totalMs": 387.85895600004653,
        "files": 386,
        "bytes": 2805054
      },
      "totalCV": 2.564643862062952,
      "totalMaxMs": 400.4243889999534
    },
    {
      "tool": "vite+deno",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 4.606827,
        "installMs": 270.974699,
        "serverMs": 200.692289,
        "pageMs": 170.29999999993015,
        "totalMs": 649.2661889999301,
        "files": 409,
        "bytes": 2808589
      },
      "totalCV": 4.0710401127727796,
      "totalMaxMs": 712.3353980000699
    },
    {
      "tool": "vite+deno",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 4.931466,
        "installMs": 11.620933,
        "serverMs": 200.370496,
        "pageMs": 171.09999999997672,
        "totalMs": 385.68866200002327,
        "files": 409,
        "bytes": 2808589
      },
      "totalCV": 3.331986324074655,
      "totalMaxMs": 409.9779150000233
    }
  ],
  "atOnce": [
    {
      "tool": "udone",
      "worktrees": 10,
      "totalMs": 910.9014990000467,
      "files": 70,
      "bytes": 100390,
      "runs": 5,
      "totalCV": 2.3567363476934178,
      "totalMaxMs": 949.7585600000466,
      "cacheBytes": 18935239
    },
    {
      "tool": "vite+npm",
      "worktrees": 10,
      "totalMs": 4852.018654000023,
      "files": 3870,
      "bytes": 831220290,
      "runs": 5,
      "totalCV": 4.306950633975439,
      "totalMaxMs": 5043.89062900007,
      "cacheBytes": 30395160
    },
    {
      "tool": "vite+pnpm",
      "worktrees": 10,
      "totalMs": 3453.0591600000703,
      "files": 3950,
      "bytes": 28375190,
      "runs": 5,
      "totalCV": 1.90674556244753,
      "totalMaxMs": 3571.135381999931,
      "cacheBytes": 80298514
    },
    {
      "tool": "vite+bun",
      "worktrees": 10,
      "totalMs": 1927.5797390000232,
      "files": 3860,
      "bytes": 28050520,
      "runs": 5,
      "totalCV": 4.4096949406690396,
      "totalMaxMs": 2072.687913,
      "cacheBytes": 80287021
    },
    {
      "tool": "vite+deno",
      "worktrees": 10,
      "totalMs": 1995.4368780000234,
      "files": 4090,
      "bytes": 28085870,
      "runs": 5,
      "totalCV": 3.401185943527349,
      "totalMaxMs": 2079.8995710000236,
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

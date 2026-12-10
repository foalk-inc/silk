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
  "commit": "7fd478b",
  "browser": "Chrome/158.0.8127.88",
  "machine": "linux/amd64, 4 cpus",
  "single": [
    {
      "tool": "udone",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 5.912133,
        "installMs": 0,
        "serverMs": 1684.751347,
        "pageMs": 140.39999999999418,
        "totalMs": 1840.9660419999882,
        "files": 7,
        "bytes": 11281
      },
      "totalCV": 5.682957990036996,
      "totalMaxMs": 2157.2448329999943
    },
    {
      "tool": "udone",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 8.21771,
        "installMs": 0,
        "serverMs": 72.820724,
        "pageMs": 134.89999999999418,
        "totalMs": 216.50148499999418,
        "files": 7,
        "bytes": 11281
      },
      "totalCV": 2.6363079028276255,
      "totalMaxMs": 229.47651100001747
    },
    {
      "tool": "vite+npm",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 5.393743,
        "installMs": 948.465599,
        "serverMs": 212.226885,
        "pageMs": 193,
        "totalMs": 1364.4636109999942,
        "files": 387,
        "bytes": 83122028
      },
      "totalCV": 1.4274859768312187,
      "totalMaxMs": 1400.3603660000233
    },
    {
      "tool": "vite+npm",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 6.021256,
        "installMs": 627.807337,
        "serverMs": 213.236706,
        "pageMs": 198.80000000001746,
        "totalMs": 1058.707837,
        "files": 387,
        "bytes": 83122029
      },
      "totalCV": 2.2634254612766127,
      "totalMaxMs": 1106.5305729999768
    },
    {
      "tool": "vite+pnpm",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 5.444148,
        "installMs": 937.672863,
        "serverMs": 225.254692,
        "pageMs": 194.30000000004657,
        "totalMs": 1358.422449000035,
        "files": 395,
        "bytes": 2837518
      },
      "totalCV": 2.6946208034779127,
      "totalMaxMs": 1473.2212490000234
    },
    {
      "tool": "vite+pnpm",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 5.992055,
        "installMs": 344.287674,
        "serverMs": 216.8357,
        "pageMs": 196.60000000003492,
        "totalMs": 764.5361629999884,
        "files": 395,
        "bytes": 2837518
      },
      "totalCV": 13.119787485013534,
      "totalMaxMs": 1154.6818969999767
    },
    {
      "tool": "vite+bun",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 5.377379,
        "installMs": 197.390141,
        "serverMs": 212.952004,
        "pageMs": 200.29999999998836,
        "totalMs": 617.3725580000116,
        "files": 386,
        "bytes": 2805052
      },
      "totalCV": 9.577609941483294,
      "totalMaxMs": 798.6148890000117
    },
    {
      "tool": "vite+bun",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 6.022416,
        "installMs": 10.408779,
        "serverMs": 218.096605,
        "pageMs": 182.79999999998836,
        "totalMs": 417.1753959999884,
        "files": 386,
        "bytes": 2805052
      },
      "totalCV": 5.03548897834604,
      "totalMaxMs": 470.38077100001163
    },
    {
      "tool": "vite+deno",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 5.417067,
        "installMs": 310.7716,
        "serverMs": 221.811354,
        "pageMs": 184.29999999998836,
        "totalMs": 723.4352200000349,
        "files": 409,
        "bytes": 2808587
      },
      "totalCV": 4.523068459290938,
      "totalMaxMs": 779.887903000035
    },
    {
      "tool": "vite+deno",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 6.003959,
        "installMs": 15.516201,
        "serverMs": 218.513547,
        "pageMs": 208.20000000001164,
        "totalMs": 447.9697530000233,
        "files": 409,
        "bytes": 2808587
      },
      "totalCV": 8.352248038722557,
      "totalMaxMs": 587.9897889999651
    }
  ],
  "atOnce": [
    {
      "tool": "udone",
      "worktrees": 10,
      "totalMs": 1155.851384,
      "files": 70,
      "bytes": 112810,
      "runs": 5,
      "totalCV": 4.369672130009733,
      "totalMaxMs": 1208.4189210000116,
      "cacheBytes": 18935319
    },
    {
      "tool": "vite+npm",
      "worktrees": 10,
      "totalMs": 5316.080469999977,
      "files": 3870,
      "bytes": 831220270,
      "runs": 5,
      "totalCV": 3.1002180938699815,
      "totalMaxMs": 5649.7568529999535,
      "cacheBytes": 30394589
    },
    {
      "tool": "vite+pnpm",
      "worktrees": 10,
      "totalMs": 4230.882339999999,
      "files": 3950,
      "bytes": 28374680,
      "runs": 5,
      "totalCV": 2.818991929308179,
      "totalMaxMs": 4394.4852599999995,
      "cacheBytes": 80298514
    },
    {
      "tool": "vite+bun",
      "worktrees": 10,
      "totalMs": 2418.807362000023,
      "files": 3860,
      "bytes": 28050500,
      "runs": 5,
      "totalCV": 4.7988894828825375,
      "totalMaxMs": 2487.227410999965,
      "cacheBytes": 80287021
    },
    {
      "tool": "vite+deno",
      "worktrees": 10,
      "totalMs": 2574.501598000011,
      "files": 4090,
      "bytes": 28085850,
      "runs": 5,
      "totalCV": 3.4363628246309985,
      "totalMaxMs": 2597.76083,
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

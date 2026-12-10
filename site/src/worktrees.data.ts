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
  "commit": "faa987b",
  "browser": "Chrome/158.0.8127.108",
  "machine": "windows/amd64, 12 cpus",
  "single": [
    {
      "tool": "udone",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 216.8799,
        "installMs": 0,
        "serverMs": 5224.3354,
        "pageMs": 1632.8342,
        "totalMs": 7248.0986,
        "files": 7,
        "bytes": 10342
      },
      "totalCV": 25.42113089313143,
      "totalMaxMs": 12961.1349
    },
    {
      "tool": "udone",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 192.3914,
        "installMs": 0,
        "serverMs": 309.7768,
        "pageMs": 1593.362,
        "totalMs": 2053.2039,
        "files": 7,
        "bytes": 10342
      },
      "totalCV": 21.708019021876538,
      "totalMaxMs": 3466.3433
    },
    {
      "tool": "vite+npm",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 203.0892,
        "installMs": 10567.9261,
        "serverMs": 1086.1667,
        "pageMs": 1383.5537,
        "totalMs": 13174.7366,
        "files": 396,
        "bytes": 51177715
      },
      "totalCV": 29.192088637347165,
      "totalMaxMs": 22154.7511
    },
    {
      "tool": "vite+npm",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 208.4958,
        "installMs": 5747.5855,
        "serverMs": 1239.0968,
        "pageMs": 1423.3795,
        "totalMs": 8563.0983,
        "files": 396,
        "bytes": 51177715
      },
      "totalCV": 31.114934331370115,
      "totalMaxMs": 17671.2709
    },
    {
      "tool": "vite+pnpm",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 238.7619,
        "installMs": 9185.7255,
        "serverMs": 2276.0732,
        "pageMs": 1819.0982,
        "totalMs": 15094.3029,
        "files": 407,
        "bytes": 2861753
      },
      "totalCV": 41.62032769476722,
      "totalMaxMs": 31609.1407
    },
    {
      "tool": "vite+pnpm",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 348.5239,
        "installMs": 3054.0819,
        "serverMs": 1525.5504,
        "pageMs": 1672.2997,
        "totalMs": 7416.0059,
        "files": 407,
        "bytes": 2861753
      },
      "totalCV": 62.282016964317876,
      "totalMaxMs": 26509.2746
    },
    {
      "tool": "vite+bun",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 241.1564,
        "installMs": 5019.2927,
        "serverMs": 2074.1299,
        "pageMs": 1433.5312,
        "totalMs": 9834.2027,
        "files": 392,
        "bytes": 2853074
      },
      "totalCV": 32.17053729589971,
      "totalMaxMs": 15523.9623
    },
    {
      "tool": "vite+bun",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 338.5177,
        "installMs": 1868.947,
        "serverMs": 1454.2406,
        "pageMs": 1559.0085,
        "totalMs": 5108.3772,
        "files": 392,
        "bytes": 2853074
      },
      "totalCV": 29.01591781775225,
      "totalMaxMs": 9968.0844
    }
  ],
  "atOnce": [
    {
      "tool": "udone",
      "worktrees": 10,
      "totalMs": 8743.6055,
      "files": 70,
      "bytes": 103420,
      "runs": 5,
      "totalCV": 18.09366902504441,
      "totalMaxMs": 12108.6522,
      "cacheBytes": 18934023
    },
    {
      "tool": "vite+npm",
      "worktrees": 10,
      "totalMs": 42908.7738,
      "files": 3960,
      "bytes": 511777127,
      "runs": 5,
      "totalCV": 23.695847037094012,
      "totalMaxMs": 65442.0554,
      "cacheBytes": 16573356
    },
    {
      "tool": "vite+pnpm",
      "worktrees": 10,
      "totalMs": 42973.5144,
      "files": 4070,
      "bytes": 28616059,
      "runs": 5,
      "totalCV": 21.765094028369845,
      "totalMaxMs": 61353.6258,
      "cacheBytes": 48348299
    },
    {
      "tool": "vite+bun",
      "worktrees": 10,
      "totalMs": 26553.2725,
      "files": 3920,
      "bytes": 28530720,
      "runs": 5,
      "totalCV": 16.422889421416198,
      "totalMaxMs": 29617.0197,
      "cacheBytes": 48321230
    }
  ],
  "versions": [
    "node v22.14.0",
    "npm 11.4.2",
    "pnpm 10.18.2",
    "bun 1.3.14",
    "git git version 2.40.1.windows.1"
  ]
};

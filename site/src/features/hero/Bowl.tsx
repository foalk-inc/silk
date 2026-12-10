// The hero's bowl of udone: drawn here, so the page loads no image. The
// steam drifts unless the reader prefers reduced motion (see style.css).
export default function Bowl() {
  return (
    <svg class="bowl" viewBox="0 0 320 270" role="img" aria-label="A steaming bowl of udon">
      <g class="steam" fill="none" stroke-linecap="round" stroke-width="5">
        <path d="M120 70c-14-16 14-26 0-44" />
        <path d="M160 64c-14-16 14-26 0-44" />
        <path d="M200 70c-14-16 14-26 0-44" />
      </g>
      <g class="chopsticks">
        <rect x="190" y="18" width="7" height="150" rx="3.5" transform="rotate(32 193 93)" />
        <rect x="212" y="22" width="7" height="150" rx="3.5" transform="rotate(40 215 97)" />
      </g>
      <ellipse class="broth" cx="160" cy="128" rx="124" ry="30" />
      <g class="noodles" fill="none" stroke-linecap="round" stroke-width="8">
        <path d="M58 128c22-10 40 10 62 0s40-12 62 0 40 10 62-2 26-4 26-4" />
        <path d="M70 140c20-8 36 8 56 0s38-10 58 0 36 8 56-2" />
        <path d="M84 116c18-8 34 8 52 0s34-10 52 0 34 8 50-2" />
      </g>
      <g class="kamaboko">
        <ellipse cx="112" cy="122" rx="20" ry="9" class="kamaboko-edge" />
        <ellipse cx="112" cy="121" rx="15" ry="6" class="kamaboko-core" />
      </g>
      <g class="negi">
        <circle cx="196" cy="118" r="5" />
        <circle cx="210" cy="126" r="4" />
        <circle cx="184" cy="132" r="4.5" />
        <circle cx="224" cy="116" r="3.5" />
      </g>
      <path class="bowl-body" d="M30 128c0 66 50 106 130 106s130-40 130-106z" />
      <path
        class="bowl-band"
        fill="none"
        stroke-width="4"
        stroke-linecap="round"
        d="M48 176c18 10 34-8 52 2s34 10 52 0 34-10 52 0 34 10 52-2 14-6 14-6"
      />
      <ellipse class="bowl-rim" cx="160" cy="128" rx="130" ry="33" fill="none" stroke-width="5" />
      <path class="bowl-foot" d="M112 232h96l-8 16h-80z" />
    </svg>
  );
}

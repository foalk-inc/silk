// The udone mark: a bowl with noodles and steam, colored by the style sheet.
export default function Logo() {
  return (
    <svg class="logo-mark" viewBox="0 0 32 32" aria-hidden="true">
      <path
        class="logo-noodles"
        d="M7 13c3-2 5 2 8 0s5-2 8 0 3 1 3 1"
        fill="none"
        stroke-width="2.4"
        stroke-linecap="round"
      />
      <path class="logo-bowl" d="M3 16h26c0 7-5 12-13 12S3 23 3 16z" />
      <path
        class="logo-steam"
        d="M12 9c-2-2 2-3 0-6M18 9c-2-2 2-3 0-6"
        fill="none"
        stroke-width="2"
        stroke-linecap="round"
      />
    </svg>
  );
}

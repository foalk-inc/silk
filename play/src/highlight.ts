const KEYWORDS = new Set([
  "import", "from", "export", "default", "function", "return", "const", "let", "var",
  "type", "interface", "if", "else", "for", "while", "switch", "case", "break",
  "continue", "new", "true", "false", "null", "undefined", "async", "await", "as",
]);

function escapeHTML(s: string): string {
  return s
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;");
}

function span(cls: string, text: string): string {
  return `<span class="${cls}">${escapeHTML(text)}</span>`;
}

const JS_TOKEN = /(\/\/[^\n]*|\/\*[\s\S]*?\*\/|"(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*'|`(?:\\.|[^`\\])*`|<\/?[A-Za-z][\w.-]*|\b\d+(?:\.\d+)?\b|\b[A-Za-z_$][\w$]*\b|[{}()[\].,:;?+-/*=<>!&|]+)/g;
const CSS_TOKEN = /(\/\*[\s\S]*?\*\/|"(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*'|#[0-9a-fA-F]{3,8}\b|--[A-Za-z0-9-]+|@[A-Za-z-]+|\b\d+(?:\.\d+)?(?:px|rem|em|vh|vw|%|s|ms)?\b|[.:;{}(),])/g;

export function highlightCode(source: string, filename: string): string {
  const isCSS = filename.endsWith(".css");
  const pattern = isCSS ? CSS_TOKEN : JS_TOKEN;
  pattern.lastIndex = 0;

  let out = "";
  let last = 0;
  for (const match of source.matchAll(pattern)) {
    const idx = match.index ?? 0;
    if (idx > last) {
      out += escapeHTML(source.slice(last, idx));
    }
    const token = match[0];
    if (isCSS) {
      out += highlightCSSToken(token);
    } else {
      out += highlightJSToken(token);
    }
    last = idx + token.length;
  }
  if (last < source.length) {
    out += escapeHTML(source.slice(last));
  }
  return out;
}

function highlightJSToken(token: string): string {
  if (token.startsWith("//") || token.startsWith("/*")) {
    return span("t-comment", token);
  }
  const ch = token[0];
  if (ch === `"` || ch === `'` || ch === "`") {
    return span("t-str", token);
  }
  if (ch === "<" && token.length > 1 && /[A-Za-z/]/.test(token[1])) {
    return span("t-tag", token);
  }
  if (/^\d/.test(token)) {
    return span("t-num", token);
  }
  if (KEYWORDS.has(token)) {
    return span("t-kw", token);
  }
  if (/^[{}()[\].,:;?+-/*=<>!&|]+$/.test(token)) {
    return span("t-punct", token);
  }
  return escapeHTML(token);
}

function highlightCSSToken(token: string): string {
  if (token.startsWith("/*")) {
    return span("t-comment", token);
  }
  if (token.startsWith(`"`) || token.startsWith(`'`)) {
    return span("t-str", token);
  }
  if (token.startsWith("--") || token.startsWith("@")) {
    return span("t-kw", token);
  }
  if (token.startsWith("#") || /^\d/.test(token)) {
    return span("t-num", token);
  }
  if (/^[.:;{}(),]$/.test(token)) {
    return span("t-punct", token);
  }
  return escapeHTML(token);
}

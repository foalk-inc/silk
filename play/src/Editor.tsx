import { createMemo, For } from "solid-js";
import { highlightCode } from "./highlight.ts";

type EditorProps = {
  filename: string;
  value: string;
  readOnly?: boolean;
  onChange?: (next: string) => void;
  onRun?: () => void;
};

export default function Editor(props: EditorProps) {
  let preRef: HTMLPreElement | undefined;
  let gutterRef: HTMLDivElement | undefined;

  const lines = createMemo(() => {
    const count = props.value.split("\n").length;
    return Array.from({ length: count }, (_, i) => i + 1);
  });

  const highlighted = createMemo(() => {
    const html = highlightCode(props.value, props.filename);
    // Keep trailing empty line height aligned with textarea.
    return props.value.endsWith("\n") ? `${html}\n` : html;
  });

  const syncScroll = (el: HTMLTextAreaElement) => {
    if (preRef) {
      preRef.scrollTop = el.scrollTop;
      preRef.scrollLeft = el.scrollLeft;
    }
    if (gutterRef) {
      gutterRef.scrollTop = el.scrollTop;
    }
  };

  const handleKeyDown = (e: KeyboardEvent & { currentTarget: HTMLTextAreaElement }) => {
    if ((e.metaKey || e.ctrlKey) && (e.key === "Enter" || e.key.toLowerCase() === "s")) {
      e.preventDefault();
      props.onRun?.();
      return;
    }
    if (props.readOnly) return;

    const el = e.currentTarget;
    const start = el.selectionStart;
    const end = el.selectionEnd;

    if (e.key === "Tab") {
      e.preventDefault();
      const val = el.value;
      if (!e.shiftKey && start === end) {
        const next = val.slice(0, start) + "  " + val.slice(end);
        updateValue(el, next, start + 2, start + 2);
        return;
      }
      const lineStart = val.lastIndexOf("\n", start - 1) + 1;
      const lineEndIdx = val.indexOf("\n", end);
      const blockEnd = lineEndIdx === -1 ? val.length : lineEndIdx;
      const block = val.slice(lineStart, blockEnd);
      const blockLines = block.split("\n");
      let firstDelta = 0;
      let totalDelta = 0;
      const updated = blockLines.map((line, i) => {
        if (e.shiftKey) {
          const remove = line.startsWith("  ") ? 2 : line.startsWith(" ") ? 1 : 0;
          if (i === 0) firstDelta = -remove;
          totalDelta -= remove;
          return line.slice(remove);
        }
        if (i === 0) firstDelta = 2;
        totalDelta += 2;
        return "  " + line;
      });
      const next = val.slice(0, lineStart) + updated.join("\n") + val.slice(blockEnd);
      const nextStart = Math.max(lineStart, start + firstDelta);
      const nextEnd = Math.max(nextStart, end + totalDelta);
      updateValue(el, next, nextStart, nextEnd);
      return;
    }

    if (e.key === "Enter" && start === end) {
      const val = el.value;
      const lineStart = val.lastIndexOf("\n", start - 1) + 1;
      const currentLine = val.slice(lineStart, start);
      const indent = currentLine.match(/^ */)?.[0] ?? "";
      if (indent.length > 0) {
        e.preventDefault();
        const next = val.slice(0, start) + "\n" + indent + val.slice(end);
        const caret = start + 1 + indent.length;
        updateValue(el, next, caret, caret);
      }
    }
  };

  const updateValue = (el: HTMLTextAreaElement, next: string, selStart: number, selEnd: number) => {
    el.value = next;
    el.setSelectionRange(selStart, selEnd);
    props.onChange?.(next);
  };

  return (
    <div class="editor-shell">
      <div
        class="editor-gutter"
        ref={(el) => {
          gutterRef = el;
        }}
        aria-hidden="true"
      >
        <For each={lines()}>{(n) => <span>{n}</span>}</For>
      </div>
      <div class="editor-stage">
        <pre
          class="editor-highlight"
          ref={(el) => {
            preRef = el;
          }}
          aria-hidden="true"
        >
          <code innerHTML={highlighted()} />
        </pre>
        <textarea
          class="editor-input"
          aria-label={`Code editor for ${props.filename}`}
          spellcheck={false}
          autocapitalize="off"
          autocomplete="off"
          readonly={props.readOnly}
          value={props.value}
          onInput={(e) => {
            props.onChange?.(e.currentTarget.value);
            syncScroll(e.currentTarget);
          }}
          onScroll={(e) => syncScroll(e.currentTarget)}
          onKeyDown={handleKeyDown}
        />
      </div>
    </div>
  );
}
